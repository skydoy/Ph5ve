// Package dns implements the small DNS server that makes the PS5 talk to us
// instead of Sony: it hijacks the User's Guide name, blocks update servers and,
// in firewall mode, forwards everything else to an upstream resolver.
package dns

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ph5ve/internal/logbus"
)

// Mode selects what happens with names that are neither hijacked nor blocked.
type Mode string

const (
	// ModeOffline answers NXDOMAIN for every other name: the console has no
	// internet at all (the safest option against firmware updates).
	ModeOffline Mode = "offline"
	// ModeFirewall forwards other names to the upstream resolver, so the PS5
	// keeps internet while the blocked servers stay unreachable.
	ModeFirewall Mode = "firewall"
)

// DNS record types used here.
const (
	TypeA     uint16 = 1
	TypeAAAA  uint16 = 28
	TypeSVCB  uint16 = 64
	TypeHTTPS uint16 = 65
	TypeANY   uint16 = 255
)

// DNS response codes.
const (
	rcodeNoError   = 0
	rcodeFormErr   = 1
	rcodeServFail  = 2
	rcodeNameError = 3
)

// Verdict is the classification of a host name.
type Verdict int

const (
	// VerdictForward means "not special": depends on the mode.
	VerdictForward Verdict = iota
	// VerdictHijack means "answer with this machine's IP".
	VerdictHijack
	// VerdictBlock means "NXDOMAIN / null IP".
	VerdictBlock
)

// Rules is the decision table applied to every DNS query.
type Rules struct {
	// HijackIP is what hijacked names resolve to (the LAN IP of this machine).
	HijackIP net.IP
	// Hijack entries are exact host names ("manuals.playstation.net") or
	// wildcard suffixes ("*.playstation.net").
	Hijack []string
	// Block entries block the domain and all its subdomains ("example.com").
	Block []string
	// Allow entries are exceptions checked before Block, using the same
	// domain + subdomain matching.
	Allow []string
	// Redirect entries resolve the domain and its subdomains to HijackIP (the
	// local box) instead of blocking them. Used by psn_to=opennp to send
	// PlayStation service names to OpenNP rather than answering NXDOMAIN.
	Redirect []string
}

// Normalize lower-cases a host name and removes a trailing dot.
func Normalize(host string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
}

// matchDomain matches a domain and all its subdomains. A leading "=" forces an
// exact match and a leading "*." is accepted and means the same as no prefix.
func matchDomain(patterns []string, host string) bool {
	for _, raw := range patterns {
		p := Normalize(raw)
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, "=") {
			if host == p[1:] {
				return true
			}
			continue
		}
		p = strings.TrimPrefix(p, "*.")
		if host == p || strings.HasSuffix(host, "."+p) {
			return true
		}
	}
	return false
}

// matchHijack matches exact names; only entries starting with "*." match
// subdomains too.
func matchHijack(patterns []string, host string) bool {
	for _, raw := range patterns {
		p := Normalize(raw)
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, "*.") {
			suffix := p[2:]
			if host == suffix || strings.HasSuffix(host, "."+suffix) {
				return true
			}
			continue
		}
		if host == p {
			return true
		}
	}
	return false
}

// Classify decides what to do with a host name. Hijack wins over Allow, and
// Allow wins over Block.
func (r *Rules) Classify(host string) Verdict {
	host = Normalize(host)
	if matchHijack(r.Hijack, host) {
		return VerdictHijack
	}
	if matchDomain(r.Allow, host) {
		return VerdictForward
	}
	if matchDomain(r.Redirect, host) {
		return VerdictHijack
	}
	if matchDomain(r.Block, host) {
		return VerdictBlock
	}
	return VerdictForward
}

// Stats are the counters shown in the panel.
type Stats struct {
	Queries     atomic.Uint64
	Hijacked    atomic.Uint64
	Blocked     atomic.Uint64
	Forwarded   atomic.Uint64
	CacheHits   atomic.Uint64
	ForwardErrs atomic.Uint64
	OfflineNX   atomic.Uint64
}

// StatsSnapshot is a plain copy of Stats for JSON.
type StatsSnapshot struct {
	Queries     uint64 `json:"queries"`
	Hijacked    uint64 `json:"hijacked"`
	Blocked     uint64 `json:"blocked"`
	Forwarded   uint64 `json:"forwarded"`
	CacheHits   uint64 `json:"cache_hits"`
	ForwardErrs uint64 `json:"forward_errors"`
	OfflineNX   uint64 `json:"offline_nxdomain"`
}

// Snapshot returns a copy of the counters.
func (s *Stats) Snapshot() StatsSnapshot {
	return StatsSnapshot{
		Queries:     s.Queries.Load(),
		Hijacked:    s.Hijacked.Load(),
		Blocked:     s.Blocked.Load(),
		Forwarded:   s.Forwarded.Load(),
		CacheHits:   s.CacheHits.Load(),
		ForwardErrs: s.ForwardErrs.Load(),
		OfflineNX:   s.OfflineNX.Load(),
	}
}

// Server answers DNS queries according to Mode and Rules.
//
// Mode and Rules may be changed at runtime with SetMode/SetRules (the panel
// does this when settings change); guard them with mu. Read them on the hot
// path through curMode/curRules so a change is seen atomically.
type Server struct {
	mu       sync.RWMutex
	Mode     Mode
	Rules    *Rules
	Upstream []string
	Timeout  time.Duration
	Log      *logbus.Bus
	Stats    *Stats
	// NullIP answers A=0.0.0.0 / AAAA=:: instead of NXDOMAIN for blocked names.
	NullIP bool

	cache *cache
}

// SetRules swaps the decision table at runtime (nil means empty).
func (s *Server) SetRules(r *Rules) {
	if r == nil {
		r = &Rules{}
	}
	s.mu.Lock()
	s.Rules = r
	s.mu.Unlock()
}

// SetMode swaps the mode (offline/firewall) at runtime.
func (s *Server) SetMode(m Mode) {
	s.mu.Lock()
	s.Mode = m
	s.mu.Unlock()
}

func (s *Server) curRules() *Rules {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Rules
}

func (s *Server) curMode() Mode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Mode
}

// NewServer builds a DNS server. A nil rules table is treated as empty.
func NewServer(mode Mode, rules *Rules, upstream []string, timeout time.Duration, log *logbus.Bus) *Server {
	if rules == nil {
		rules = &Rules{}
	}
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Server{
		Mode:     mode,
		Rules:    rules,
		Upstream: upstream,
		Timeout:  timeout,
		Log:      log,
		Stats:    &Stats{},
		cache:    newCache(512),
	}
}

func (s *Server) logf(level, format string, args ...any) {
	if s.Log != nil {
		s.Log.Add("DNS", level, format, args...)
	}
}

type rr struct {
	Type uint16
	TTL  uint32
	Data []byte
}

// Handle processes one UDP query and returns the response bytes, or nil when
// the packet should be ignored.
func (s *Server) Handle(query []byte) []byte {
	return s.HandleNetwork(query, "udp")
}

// HandleNetwork processes one query. network is "udp" or "tcp" and selects the
// upstream transport used in firewall mode.
func (s *Server) HandleNetwork(query []byte, network string) []byte {
	if len(query) < 12 {
		return nil
	}
	// QR bit set: this is a response, not a query.
	if query[2]&0x80 != 0 {
		return nil
	}
	if binary.BigEndian.Uint16(query[4:6]) != 1 {
		return nil
	}
	host, off, ok := readName(query, 12)
	if !ok || off+4 > len(query) {
		return nil
	}
	qtype := binary.BigEndian.Uint16(query[off : off+2])
	qEnd := off + 4

	s.Stats.Queries.Add(1)
	host = Normalize(host)
	if host == "" {
		return buildLocal(query, qEnd, rcodeFormErr, nil)
	}

	rules := s.curRules()
	switch rules.Classify(host) {
	case VerdictHijack:
		s.Stats.Hijacked.Add(1)
		var answers []rr
		if qtype == TypeA || qtype == TypeANY {
			if ip4 := rules.HijackIP.To4(); ip4 != nil {
				answers = append(answers, rr{Type: TypeA, TTL: 60, Data: []byte(ip4)})
			}
		}
		// AAAA, HTTPS, SVCB and anything else: NOERROR with no answers so the
		// console does not wait for a timeout.
		s.logf("info", "%s → %s (jailbreak, type %d)", host, rules.HijackIP, qtype)
		return buildLocal(query, qEnd, rcodeNoError, answers)

	case VerdictBlock:
		s.Stats.Blocked.Add(1)
		if s.NullIP {
			s.logf("info", "%s → %s (blocked)", host, nullDescription(qtype))
			return buildLocal(query, qEnd, rcodeNoError, nullAnswers(qtype))
		}
		s.logf("info", "%s → NXDOMAIN (blocked)", host)
		return buildLocal(query, qEnd, rcodeNameError, nil)
	}

	if s.curMode() != ModeFirewall {
		s.Stats.OfflineNX.Add(1)
		s.logf("debug", "%s → NXDOMAIN (offline)", host)
		return buildLocal(query, qEnd, rcodeNameError, nil)
	}

	if resp, hit := s.cache.get(host, qtype, query[0:2]); hit {
		s.Stats.Forwarded.Add(1)
		s.Stats.CacheHits.Add(1)
		return resp
	}
	resp, err := s.forward(query, network)
	if err != nil {
		s.Stats.ForwardErrs.Add(1)
		s.logf("warn", "%s → SERVFAIL (%v)", host, err)
		return buildLocal(query, qEnd, rcodeServFail, nil)
	}
	s.Stats.Forwarded.Add(1)
	s.cache.put(host, qtype, resp)
	s.logf("debug", "%s → forwarded (type %d)", host, qtype)
	return resp
}

func nullAnswers(qtype uint16) []rr {
	switch qtype {
	case TypeA:
		return []rr{{Type: TypeA, TTL: 60, Data: []byte{0, 0, 0, 0}}}
	case TypeAAAA:
		return []rr{{Type: TypeAAAA, TTL: 60, Data: make([]byte, 16)}}
	default:
		return nil
	}
}

func nullDescription(qtype uint16) string {
	switch qtype {
	case TypeA:
		return "0.0.0.0"
	case TypeAAAA:
		return "::"
	default:
		return "no answer"
	}
}

func buildLocal(query []byte, qEnd int, rcode int, answers []rr) []byte {
	qflags := binary.BigEndian.Uint16(query[2:4])
	flags := uint16(0x8000) | 0x0400 | (qflags & 0x0100) | 0x0080 | uint16(rcode&0x0f)
	out := make([]byte, 0, qEnd+16+len(answers)*24)
	out = append(out, query[0], query[1])
	out = append(out, byte(flags>>8), byte(flags))
	// QDCOUNT=1, ANCOUNT=len(answers), NSCOUNT=0, ARCOUNT=0
	out = append(out, 0, 1, byte(len(answers)>>8), byte(len(answers)), 0, 0, 0, 0)
	out = append(out, query[12:qEnd]...)
	for _, a := range answers {
		out = append(out, 0xc0, 0x0c)
		out = append(out, byte(a.Type>>8), byte(a.Type))
		out = append(out, 0, 1) // class IN
		out = append(out, byte(a.TTL>>24), byte(a.TTL>>16), byte(a.TTL>>8), byte(a.TTL))
		out = append(out, byte(len(a.Data)>>8), byte(len(a.Data)))
		out = append(out, a.Data...)
	}
	return out
}

// readName parses a DNS name starting at off (following compression pointers)
// and returns the name and the offset just after the name in the original
// stream.
func readName(msg []byte, off int) (string, int, bool) {
	var labels []string
	endOff := -1
	jumps := 0
	for {
		if off < 0 || off >= len(msg) {
			return "", 0, false
		}
		l := int(msg[off])
		if l == 0 {
			if endOff < 0 {
				endOff = off + 1
			}
			break
		}
		switch l & 0xc0 {
		case 0xc0:
			if off+1 >= len(msg) {
				return "", 0, false
			}
			ptr := int(binary.BigEndian.Uint16(msg[off:off+2]) & 0x3fff)
			if endOff < 0 {
				endOff = off + 2
			}
			jumps++
			if jumps > 32 || ptr >= len(msg) {
				return "", 0, false
			}
			off = ptr
		case 0x00:
			if off+1+l > len(msg) {
				return "", 0, false
			}
			labels = append(labels, string(msg[off+1:off+1+l]))
			if len(labels) > 127 {
				return "", 0, false
			}
			off += 1 + l
		default:
			return "", 0, false
		}
	}
	return strings.Join(labels, "."), endOff, true
}

// NormalizeUpstream adds ":53" when the upstream has no port.
func NormalizeUpstream(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(s); err == nil {
		return s
	}
	return net.JoinHostPort(strings.Trim(s, "[]"), "53")
}

func (s *Server) forward(query []byte, network string) ([]byte, error) {
	var lastErr error
	for _, raw := range s.Upstream {
		upstream := NormalizeUpstream(raw)
		if upstream == "" {
			continue
		}
		resp, err := exchange(query, upstream, network, s.Timeout)
		if err != nil {
			lastErr = err
			continue
		}
		// Truncated UDP answer: retry over TCP to get the full response.
		if network == "udp" && len(resp) >= 4 && resp[2]&0x02 != 0 {
			if full, terr := exchange(query, upstream, "tcp", s.Timeout); terr == nil {
				return full, nil
			}
		}
		return resp, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no upstream DNS server configured")
	}
	return nil, lastErr
}

func exchange(query []byte, upstream, network string, timeout time.Duration) ([]byte, error) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial(network, upstream)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	if network == "tcp" {
		if len(query) > 0xffff {
			return nil, errors.New("DNS question too large")
		}
		buf := make([]byte, 2+len(query))
		binary.BigEndian.PutUint16(buf[:2], uint16(len(query)))
		copy(buf[2:], query)
		if _, err := conn.Write(buf); err != nil {
			return nil, err
		}
		var lb [2]byte
		if _, err := io.ReadFull(conn, lb[:]); err != nil {
			return nil, err
		}
		resp := make([]byte, int(binary.BigEndian.Uint16(lb[:])))
		if _, err := io.ReadFull(conn, resp); err != nil {
			return nil, err
		}
		if len(resp) < 12 || resp[0] != query[0] || resp[1] != query[1] {
			return nil, errors.New("invalid DNS response from upstream")
		}
		return resp, nil
	}

	if _, err := conn.Write(query); err != nil {
		return nil, err
	}
	buf := make([]byte, 65535)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	resp := buf[:n]
	if len(resp) < 12 || resp[0] != query[0] || resp[1] != query[1] {
		return nil, errors.New("invalid DNS response from upstream")
	}
	return resp, nil
}

// Listeners holds the UDP and TCP sockets of a running DNS server.
type Listeners struct {
	UDP net.PacketConn
	TCP net.Listener
}

// UDPAddr is the address the UDP socket is bound to.
func (l *Listeners) UDPAddr() net.Addr { return l.UDP.LocalAddr() }

// TCPAddr is the address the TCP socket is bound to.
func (l *Listeners) TCPAddr() net.Addr { return l.TCP.Addr() }

// Listen binds UDP and TCP on addr (for example "0.0.0.0:53") and starts
// serving. The sockets are closed when ctx is cancelled.
func (s *Server) Listen(ctx context.Context, addr string) (*Listeners, error) {
	udp, err := net.ListenPacket("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("DNS UDP %s: %w", addr, err)
	}
	tcp, err := net.Listen("tcp", addr)
	if err != nil {
		_ = udp.Close()
		return nil, fmt.Errorf("DNS TCP %s: %w", addr, err)
	}
	l := &Listeners{UDP: udp, TCP: tcp}
	go s.serveUDP(ctx, udp)
	go s.serveTCP(tcp)
	go func() {
		<-ctx.Done()
		_ = udp.Close()
		_ = tcp.Close()
	}()
	return l, nil
}

func (s *Server) serveUDP(ctx context.Context, conn net.PacketConn) {
	sem := make(chan struct{}, 128)
	for {
		buf := make([]byte, 4096)
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return
		}
		query := buf[:n]
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			resp := s.Handle(query)
			if resp != nil {
				_, _ = conn.WriteTo(resp, addr)
			}
		}()
	}
}

func (s *Server) serveTCP(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go s.handleTCPConn(conn)
	}
}

func (s *Server) handleTCPConn(conn net.Conn) {
	defer conn.Close()
	for {
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		var lb [2]byte
		if _, err := io.ReadFull(conn, lb[:]); err != nil {
			return
		}
		n := int(binary.BigEndian.Uint16(lb[:]))
		if n == 0 {
			return
		}
		query := make([]byte, n)
		if _, err := io.ReadFull(conn, query); err != nil {
			return
		}
		resp := s.HandleNetwork(query, "tcp")
		if resp == nil {
			return
		}
		out := make([]byte, 2+len(resp))
		binary.BigEndian.PutUint16(out[:2], uint16(len(resp)))
		copy(out[2:], resp)
		if _, err := conn.Write(out); err != nil {
			return
		}
	}
}

// ---------------------------------------------------------------------------
// Response cache (firewall mode)
// ---------------------------------------------------------------------------

type cacheKey struct {
	host  string
	qtype uint16
}

type cacheEntry struct {
	resp []byte
	exp  time.Time
}

type cache struct {
	mu  sync.Mutex
	m   map[cacheKey]cacheEntry
	max int
}

func newCache(max int) *cache {
	if max <= 0 {
		max = 256
	}
	return &cache{m: make(map[cacheKey]cacheEntry), max: max}
}

func (c *cache) get(host string, qtype uint16, id []byte) ([]byte, bool) {
	key := cacheKey{host: host, qtype: qtype}
	c.mu.Lock()
	e, ok := c.m[key]
	if ok && time.Now().After(e.exp) {
		delete(c.m, key)
		ok = false
	}
	c.mu.Unlock()
	if !ok {
		return nil, false
	}
	out := append([]byte(nil), e.resp...)
	copy(out[0:2], id)
	return out, true
}

func (c *cache) put(host string, qtype uint16, resp []byte) {
	ttl, ok := minTTL(resp)
	if !ok || ttl == 0 {
		ttl = 60
	}
	if ttl < 30 {
		ttl = 30
	}
	if ttl > 3600 {
		ttl = 3600
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) >= c.max {
		c.m = make(map[cacheKey]cacheEntry)
	}
	c.m[cacheKey{host: host, qtype: qtype}] = cacheEntry{
		resp: append([]byte(nil), resp...),
		exp:  time.Now().Add(time.Duration(ttl) * time.Second),
	}
}

// minTTL walks a response and returns the smallest TTL among the answer RRs.
func minTTL(msg []byte) (uint32, bool) {
	if len(msg) < 12 {
		return 0, false
	}
	qd := int(binary.BigEndian.Uint16(msg[4:6]))
	an := int(binary.BigEndian.Uint16(msg[6:8]))
	off := 12
	for i := 0; i < qd; i++ {
		_, next, ok := readName(msg, off)
		if !ok {
			return 0, false
		}
		off = next + 4
		if off > len(msg) {
			return 0, false
		}
	}
	var min uint32
	found := false
	for i := 0; i < an; i++ {
		_, next, ok := readName(msg, off)
		if !ok {
			return 0, false
		}
		off = next
		if off+10 > len(msg) {
			return 0, false
		}
		ttl := binary.BigEndian.Uint32(msg[off+4 : off+8])
		rdlen := int(binary.BigEndian.Uint16(msg[off+8 : off+10]))
		off += 10 + rdlen
		if off > len(msg) {
			return 0, false
		}
		if !found || ttl < min {
			min = ttl
			found = true
		}
	}
	return min, found
}
