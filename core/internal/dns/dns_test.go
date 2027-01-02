package dns

import (
	"context"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// buildQuery builds a minimal DNS query with RD=1.
func buildQuery(id uint16, name string, qtype uint16) []byte {
	b := []byte{byte(id >> 8), byte(id), 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		if label == "" {
			continue
		}
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	b = append(b, 0)
	b = append(b, byte(qtype>>8), byte(qtype), 0, 1)
	return b
}

type parsedAnswer struct {
	Type uint16
	TTL  uint32
	Data []byte
}

// parseResponse extracts the RCODE and the answer records of a response.
func parseResponse(t *testing.T, msg []byte) (int, []parsedAnswer) {
	t.Helper()
	if len(msg) < 12 {
		t.Fatalf("short response: %d bytes", len(msg))
	}
	rcode := int(msg[3] & 0x0f)
	qd := int(binary.BigEndian.Uint16(msg[4:6]))
	an := int(binary.BigEndian.Uint16(msg[6:8]))
	off := 12
	for i := 0; i < qd; i++ {
		_, next, ok := readName(msg, off)
		if !ok {
			t.Fatalf("invalid name in the question")
		}
		off = next + 4
	}
	var out []parsedAnswer
	for i := 0; i < an; i++ {
		_, next, ok := readName(msg, off)
		if !ok {
			t.Fatalf("invalid name in the answer")
		}
		off = next
		if off+10 > len(msg) {
			t.Fatalf("truncated response")
		}
		typ := binary.BigEndian.Uint16(msg[off : off+2])
		ttl := binary.BigEndian.Uint32(msg[off+4 : off+8])
		rdlen := int(binary.BigEndian.Uint16(msg[off+8 : off+10]))
		off += 10
		if off+rdlen > len(msg) {
			t.Fatalf("truncated rdata")
		}
		out = append(out, parsedAnswer{Type: typ, TTL: ttl, Data: append([]byte(nil), msg[off:off+rdlen]...)})
		off += rdlen
	}
	return rcode, out
}

func testRules() *Rules {
	return &Rules{
		HijackIP: net.ParseIP("192.168.1.50"),
		Hijack:   []string{"manuals.playstation.net"},
		Block:    []string{"dus01.ps5.update.playstation.net", "update.playstation.net.edgesuite.net"},
	}
}

func TestRulesClassify(t *testing.T) {
	r := &Rules{
		HijackIP: net.ParseIP("10.0.0.2"),
		Hijack:   []string{"manuals.playstation.net", "*.example.org"},
		Block:    []string{"update.playstation.net", "=exact.test"},
		Allow:    []string{"allowed.update.playstation.net"},
	}
	cases := []struct {
		host string
		want Verdict
	}{
		{"manuals.playstation.net", VerdictHijack},
		{"MANUALS.PlayStation.Net.", VerdictHijack},
		{"sub.manuals.playstation.net", VerdictForward}, // hijack without *. is exact
		{"example.org", VerdictHijack},
		{"a.b.example.org", VerdictHijack},
		{"update.playstation.net", VerdictBlock},
		{"dus01.ps5.update.playstation.net", VerdictBlock},
		{"allowed.update.playstation.net", VerdictForward},
		{"sub.allowed.update.playstation.net", VerdictForward},
		{"exact.test", VerdictBlock},
		{"sub.exact.test", VerdictForward}, // "=" forces exact
		{"www.google.com", VerdictForward},
		{"", VerdictForward},
	}
	for _, tc := range cases {
		if got := r.Classify(tc.host); got != tc.want {
			t.Errorf("Classify(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestHijackAnswers(t *testing.T) {
	srv := NewServer(ModeOffline, testRules(), nil, time.Second, nil)

	q := buildQuery(0x1234, "manuals.playstation.net", TypeA)
	resp := srv.Handle(q)
	if resp == nil {
		t.Fatal("no answer")
	}
	if resp[0] != 0x12 || resp[1] != 0x34 {
		t.Fatalf("ID not preserved: %x", resp[:2])
	}
	if resp[2]&0x80 == 0 {
		t.Fatalf("QR bit not set")
	}
	rcode, answers := parseResponse(t, resp)
	if rcode != rcodeNoError {
		t.Fatalf("rcode = %d, want 0", rcode)
	}
	if len(answers) != 1 || answers[0].Type != TypeA || !net.IP(answers[0].Data).Equal(net.ParseIP("192.168.1.50")) {
		t.Fatalf("unexpected A answer: %+v", answers)
	}

	// Case-insensitive and trailing dot.
	for _, name := range []string{"MANUALS.PLAYSTATION.NET", "manuals.playstation.net."} {
		_, ans := parseResponse(t, srv.Handle(buildQuery(7, name, TypeA)))
		if len(ans) != 1 || !net.IP(ans[0].Data).Equal(net.ParseIP("192.168.1.50")) {
			t.Errorf("%q: unexpected A answer: %+v", name, ans)
		}
	}

	// AAAA and HTTPS return NOERROR with no answers (no timeout on the console).
	for _, qt := range []uint16{TypeAAAA, TypeHTTPS, TypeSVCB} {
		rc, ans := parseResponse(t, srv.Handle(buildQuery(9, "manuals.playstation.net", qt)))
		if rc != rcodeNoError || len(ans) != 0 {
			t.Errorf("type %d: rcode=%d answers=%d, want NOERROR/0", qt, rc, len(ans))
		}
	}

	// ANY returns the A record.
	_, ans := parseResponse(t, srv.Handle(buildQuery(10, "manuals.playstation.net", TypeANY)))
	if len(ans) != 1 || ans[0].Type != TypeA {
		t.Errorf("ANY: unexpected answers: %+v", ans)
	}
}

func TestBlockedUpdates(t *testing.T) {
	srv := NewServer(ModeFirewall, testRules(), nil, time.Second, nil)
	for _, name := range []string{
		"dus01.ps5.update.playstation.net",
		"DUS01.PS5.UPDATE.PLAYSTATION.NET.",
		"sub.dus01.ps5.update.playstation.net",
		"ps5.cdn.update.playstation.net.edgesuite.net",
	} {
		resp := srv.Handle(buildQuery(1, name, TypeA))
		rc, ans := parseResponse(t, resp)
		if rc != rcodeNameError || len(ans) != 0 {
			t.Errorf("%q: rcode=%d answers=%d, want NXDOMAIN without answers", name, rc, len(ans))
		}
	}
	if got := srv.Stats.Snapshot(); got.Blocked != 4 || got.Forwarded != 0 {
		t.Errorf("stats = %+v", got)
	}
}

func TestOfflineModeBlocksEverythingElse(t *testing.T) {
	up := startFakeUpstream(t, func(q []byte) []byte {
		return upstreamAnswer(t, q, [][4]byte{{1, 2, 3, 4}}, 300)
	})
	defer up.Close()

	srv := NewServer(ModeOffline, testRules(), []string{up.Addr()}, time.Second, nil)
	resp := srv.Handle(buildQuery(0x2222, "www.google.com", TypeA))
	rc, ans := parseResponse(t, resp)
	if rc != rcodeNameError || len(ans) != 0 {
		t.Fatalf("rcode=%d answers=%d, want NXDOMAIN", rc, len(ans))
	}
	if n := up.count.Load(); n != 0 {
		t.Fatalf("upstream was contacted %d times in offline mode", n)
	}
	if got := srv.Stats.OfflineNX.Load(); got != 1 {
		t.Fatalf("offline_nxdomain = %d, want 1", got)
	}
}

func TestFirewallModeForwardsAndCaches(t *testing.T) {
	up := startFakeUpstream(t, func(q []byte) []byte {
		return upstreamAnswer(t, q, [][4]byte{{93, 184, 215, 14}}, 300)
	})
	defer up.Close()

	srv := NewServer(ModeFirewall, testRules(), []string{up.Addr()}, time.Second, nil)

	resp1 := srv.Handle(buildQuery(0x0101, "example.com", TypeA))
	rc, ans := parseResponse(t, resp1)
	if rc != rcodeNoError || len(ans) != 1 || !net.IP(ans[0].Data).Equal(net.ParseIP("93.184.215.14")) {
		t.Fatalf("unexpected 1st response: rcode=%d ans=%+v", rc, ans)
	}
	if resp1[0] != 0x01 || resp1[1] != 0x01 {
		t.Fatalf("wrong ID in the 1st response")
	}

	// Second query with a different ID must be served from cache with the new ID.
	resp2 := srv.Handle(buildQuery(0x0202, "example.com", TypeA))
	if resp2[0] != 0x02 || resp2[1] != 0x02 {
		t.Fatalf("ID of the 2nd response was not corrected: %x", resp2[:2])
	}
	rc, ans = parseResponse(t, resp2)
	if rc != rcodeNoError || len(ans) != 1 || !net.IP(ans[0].Data).Equal(net.ParseIP("93.184.215.14")) {
		t.Fatalf("unexpected 2nd response: rcode=%d ans=%+v", rc, ans)
	}
	if n := up.count.Load(); n != 1 {
		t.Fatalf("upstream contacted %d times, want 1 (cache)", n)
	}
	st := srv.Stats.Snapshot()
	if st.Forwarded != 2 || st.CacheHits != 1 || st.ForwardErrs != 0 {
		t.Fatalf("stats = %+v", st)
	}
}

func TestFirewallModeUpstreamFailure(t *testing.T) {
	// 127.0.0.1:1 is not expected to have a DNS server; very short timeout.
	srv := NewServer(ModeFirewall, testRules(), []string{"127.0.0.1:1"}, 200*time.Millisecond, nil)
	resp := srv.Handle(buildQuery(0x3333, "example.com", TypeA))
	rc, ans := parseResponse(t, resp)
	if rc != rcodeServFail || len(ans) != 0 {
		t.Fatalf("rcode=%d answers=%d, want SERVFAIL", rc, len(ans))
	}
	if srv.Stats.ForwardErrs.Load() != 1 {
		t.Fatalf("forward_errors = %d, want 1", srv.Stats.ForwardErrs.Load())
	}
}

func TestNullIPMode(t *testing.T) {
	srv := NewServer(ModeFirewall, testRules(), nil, time.Second, nil)
	srv.NullIP = true

	rc, ans := parseResponse(t, srv.Handle(buildQuery(1, "dus01.ps5.update.playstation.net", TypeA)))
	if rc != rcodeNoError || len(ans) != 1 || !net.IP(ans[0].Data).Equal(net.IPv4zero) {
		t.Fatalf("A: rcode=%d ans=%+v", rc, ans)
	}
	rc, ans = parseResponse(t, srv.Handle(buildQuery(2, "dus01.ps5.update.playstation.net", TypeAAAA)))
	if rc != rcodeNoError || len(ans) != 1 || len(ans[0].Data) != 16 {
		t.Fatalf("AAAA: rcode=%d ans=%+v", rc, ans)
	}
}

func TestMalformedQueriesAreIgnored(t *testing.T) {
	srv := NewServer(ModeOffline, testRules(), nil, time.Second, nil)

	if resp := srv.Handle([]byte{1, 2, 3}); resp != nil {
		t.Error("short packet should be ignored")
	}
	// QR=1 (it is a response, not a query).
	resp := buildQuery(1, "manuals.playstation.net", TypeA)
	resp[2] |= 0x80
	if srv.Handle(resp) != nil {
		t.Error("DNS response should not be handled as a question")
	}
	// QDCOUNT=0
	q := buildQuery(1, "manuals.playstation.net", TypeA)
	q[4], q[5] = 0, 0
	if srv.Handle(q) != nil {
		t.Error("QDCOUNT=0 should be ignored")
	}
	// Truncated name: label says 10 bytes but nothing follows.
	if srv.Handle([]byte{0, 1, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 10, 'a'}) != nil {
		t.Error("truncated name should be ignored")
	}
	// Compression loop.
	loop := []byte{0, 1, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0xc0, 12, 0, 1, 0, 1}
	if srv.Handle(loop) != nil {
		t.Error("compression loop should be ignored")
	}
}

func TestListenUDPAndTCP(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := NewServer(ModeFirewall, testRules(), nil, time.Second, nil)
	l, err := srv.Listen(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	// --- UDP ---
	uc, err := net.Dial(l.UDPAddr().Network(), l.UDPAddr().String())
	if err != nil {
		t.Fatalf("dial udp: %v", err)
	}
	defer uc.Close()
	_ = uc.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := uc.Write(buildQuery(0x0a0a, "manuals.playstation.net", TypeA)); err != nil {
		t.Fatalf("write udp: %v", err)
	}
	buf := make([]byte, 4096)
	n, err := uc.Read(buf)
	if err != nil {
		t.Fatalf("read udp: %v", err)
	}
	rc, ans := parseResponse(t, buf[:n])
	if rc != rcodeNoError || len(ans) != 1 || !net.IP(ans[0].Data).Equal(net.ParseIP("192.168.1.50")) {
		t.Fatalf("UDP: rcode=%d ans=%+v", rc, ans)
	}

	// --- TCP ---
	tc, err := net.Dial(l.TCPAddr().Network(), l.TCPAddr().String())
	if err != nil {
		t.Fatalf("dial tcp: %v", err)
	}
	defer tc.Close()
	_ = tc.SetDeadline(time.Now().Add(2 * time.Second))
	q := buildQuery(0x0b0b, "manuals.playstation.net", TypeA)
	frame := []byte{byte(len(q) >> 8), byte(len(q))}
	frame = append(frame, q...)
	if _, err := tc.Write(frame); err != nil {
		t.Fatalf("write tcp: %v", err)
	}
	var lb [2]byte
	if _, err := readFull(tc, lb[:]); err != nil {
		t.Fatalf("read len tcp: %v", err)
	}
	resp := make([]byte, binary.BigEndian.Uint16(lb[:]))
	if _, err := readFull(tc, resp); err != nil {
		t.Fatalf("read tcp: %v", err)
	}
	rc, ans = parseResponse(t, resp)
	if rc != rcodeNoError || len(ans) != 1 || !net.IP(ans[0].Data).Equal(net.ParseIP("192.168.1.50")) {
		t.Fatalf("TCP: rcode=%d ans=%+v", rc, ans)
	}

	// Cancelling the context closes the sockets.
	cancel()
	time.Sleep(50 * time.Millisecond)
	if _, err := net.DialTimeout("tcp", l.TCPAddr().String(), 200*time.Millisecond); err == nil {
		t.Error("TCP socket still accepts connections after cancelling")
	}
}

func TestNormalizeUpstreamAndNormalize(t *testing.T) {
	cases := map[string]string{
		"":                 "",
		"9.9.9.9":          "9.9.9.9:53",
		"9.9.9.9:5353":     "9.9.9.9:5353",
		"2620:fe::fe":      "[2620:fe::fe]:53",
		"[2620:fe::fe]:53": "[2620:fe::fe]:53",
	}
	for in, want := range cases {
		if got := NormalizeUpstream(in); got != want {
			t.Errorf("NormalizeUpstream(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Normalize("  Manuals.PlayStation.NET. "); got != "manuals.playstation.net" {
		t.Errorf("Normalize = %q", got)
	}
}

func TestMinTTL(t *testing.T) {
	q := buildQuery(1, "example.com", TypeA)
	resp := upstreamAnswerMixedTTL(t, q, 300, 90)
	ttl, ok := minTTL(resp)
	if !ok || ttl != 90 {
		t.Fatalf("minTTL = %d, %v; want 90, true", ttl, ok)
	}
	// NXDOMAIN with no answers -> ok=false.
	nx := buildNX(t, q)
	if _, ok := minTTL(nx); ok {
		t.Fatal("minTTL should not find answers in an NXDOMAIN")
	}
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func readFull(c net.Conn, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := c.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func questionEnd(t *testing.T, q []byte) int {
	t.Helper()
	_, off, ok := readName(q, 12)
	if !ok {
		t.Fatal("invalid question in the helper")
	}
	return off + 4
}

func upstreamAnswer(t *testing.T, q []byte, ips [][4]byte, ttl uint32) []byte {
	t.Helper()
	qEnd := questionEnd(t, q)
	out := []byte{q[0], q[1], 0x81, 0x80, 0, 1, byte(len(ips) >> 8), byte(len(ips)), 0, 0, 0, 0}
	out = append(out, q[12:qEnd]...)
	for _, ip := range ips {
		out = append(out, 0xc0, 0x0c, 0, 1, 0, 1)
		out = append(out, byte(ttl>>24), byte(ttl>>16), byte(ttl>>8), byte(ttl))
		out = append(out, 0, 4, ip[0], ip[1], ip[2], ip[3])
	}
	return out
}

func upstreamAnswerMixedTTL(t *testing.T, q []byte, ttl1, ttl2 uint32) []byte {
	t.Helper()
	a := upstreamAnswer(t, q, [][4]byte{{1, 1, 1, 1}}, ttl1)
	b := upstreamAnswer(t, q, [][4]byte{{2, 2, 2, 2}}, ttl2)
	// Keep header + question + first answer from a, append second answer from b.
	firstAns := questionEnd(t, q)
	// The second answer starts right after the question of b and is 16 bytes
	// long (2-byte name pointer + 10 fixed fields + 4-byte IPv4 rdata).
	second := b[firstAns:]
	out := append([]byte(nil), a...)
	out[7] = 2 // ANCOUNT = 2
	out = append(out, second...)
	return out
}

func buildNX(t *testing.T, q []byte) []byte {
	t.Helper()
	qEnd := questionEnd(t, q)
	out := []byte{q[0], q[1], 0x81, 0x83, 0, 1, 0, 0, 0, 0, 0, 0}
	out = append(out, q[12:qEnd]...)
	return out
}

type fakeUpstream struct {
	conn  net.PacketConn
	count atomic.Int64
	mu    sync.Mutex
	seen  []string
}

func (f *fakeUpstream) Addr() string { return f.conn.LocalAddr().String() }
func (f *fakeUpstream) Close()       { _ = f.conn.Close() }

func startFakeUpstream(t *testing.T, handler func(q []byte) []byte) *fakeUpstream {
	t.Helper()
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("fake upstream: %v", err)
	}
	f := &fakeUpstream{conn: conn}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, addr, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}
			f.count.Add(1)
			q := append([]byte(nil), buf[:n]...)
			host, _, _ := readName(q, 12)
			f.mu.Lock()
			f.seen = append(f.seen, host)
			f.mu.Unlock()
			if resp := handler(q); resp != nil {
				_, _ = conn.WriteTo(resp, addr)
			}
		}
	}()
	t.Cleanup(func() { _ = conn.Close() })
	return f
}

func TestRedirectClassifiesAsHijack(t *testing.T) {
	r := &Rules{Redirect: []string{"playstation.net"}, Block: []string{"example.com"}}
	if got := r.Classify("auth.playstation.net"); got != VerdictHijack {
		t.Fatalf("redirect subdomain: got %v want hijack", got)
	}
	if got := r.Classify("example.com"); got != VerdictBlock {
		t.Fatalf("block still works: got %v want block", got)
	}
}
