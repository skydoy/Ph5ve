// Package fwrouter serve uma pasta estática de jailbreak diferente consoante
// o firmware da PS5 detetado no User-Agent HTTP.
//
// A ideia é simples: cada firmware tem os seus próprios offsets e exploits,
// por isso o HenKatio embutido só cobre 14.00/14.10/14.20/14.22/14.23. Para
// outro firmware (por exemplo 13.60) o utilizador coloca uma pasta própria em
// <root>/<versão>/index.html e este router entrega essa pasta quando o
// User-Agent diz "PlayStation 5/<versão>". Sem pasta correspondente (ou sem
// User-Agent, ou firmware desconhecido) a resposta vem do handler de fallback
// (normalmente o site HenKatio embutido).
package fwrouter

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"

	"ph5ve/internal/logbus"
	"ph5ve/internal/web"
)

var (
	// versionRE valida nomes de pasta/versão: apenas "major.minor" numérico.
	// Isto impede path traversal (ex.: "../../etc") em ?fw= ou em nomes de
	// subpastas do root.
	versionRE = regexp.MustCompile(`^\d+\.\d+$`)
	// uaRE extrai a versão do User-Agent da PS5. Aceita "PlayStation 5/14.22"
	// e também "PS5/14.22", sem distinguir maiúsculas/minúsculas.
	uaRE = regexp.MustCompile(`(?i)(?:PlayStation\s*5|PS5)\s*/\s*(\d+\.\d+)`)
)

// ParseFirmware devolve a versão de firmware PS5 presente no User-Agent
// (ex.: "14.22"), ou "" se não houver User-Agent de PS5 reconhecível.
// User-Agents de PS4 ("PlayStation 4/11.00") devolvem "".
func ParseFirmware(ua string) string {
	m := uaRE.FindStringSubmatch(ua)
	if len(m) < 2 {
		return ""
	}
	if !versionRE.MatchString(m[1]) {
		return ""
	}
	return m[1]
}

// Router escolhe a pasta de jailbreak por firmware e cai no fallback quando
// não existe pasta para a versão detetada.
type Router struct {
	root     string
	fallback http.Handler
	log      *logbus.Bus

	mu       sync.RWMutex
	handlers map[string]http.Handler
	logged   map[string]bool
}

// New cria um Router que procura subpastas <versão>/index.html dentro de root.
// fallback é servido quando nenhuma pasta corresponde (pode ser nil, caso em
// que o router responde 404).
func New(root string, fallback http.Handler, log *logbus.Bus) *Router {
	return &Router{
		root:     root,
		fallback: fallback,
		log:      log,
		handlers: make(map[string]http.Handler),
		logged:   make(map[string]bool),
	}
}

func (rt *Router) logf(level, format string, args ...any) {
	if rt.log != nil {
		rt.log.Add("FW", level, format, args...)
	}
}

// logOnce escreve no log uma única vez por chave.
func (rt *Router) logOnce(key, level, format string, args ...any) {
	rt.mu.Lock()
	if rt.logged[key] {
		rt.mu.Unlock()
		return
	}
	rt.logged[key] = true
	rt.mu.Unlock()
	rt.logf(level, format, args...)
}

// isLoopback indica se o RemoteAddr vem da própria máquina (127.0.0.0/8 ou ::1).
func isLoopback(remoteAddr string) bool {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	host = trimBrackets(host)
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func trimBrackets(s string) string {
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1]
	}
	return s
}

// firmwareFor devolve o firmware efetivo do pedido. O override ?fw=<versão>
// só é aceite quando o pedido vem de loopback (debug local); versões que não
// passem em versionRE são ignoradas.
func (rt *Router) firmwareFor(r *http.Request) string {
	fw := ParseFirmware(r.UserAgent())
	if q := r.URL.Query().Get("fw"); q != "" && isLoopback(r.RemoteAddr) {
		if versionRE.MatchString(q) {
			fw = q
		} else {
			rt.logOnce("badfw:"+q, "debug", "override ?fw=%q ignorado (versão inválida)", q)
		}
	}
	return fw
}

// handlerFor devolve (e guarda em cache) o handler da pasta <root>/<fw>.
// Devolve nil se a pasta ou o index.html não existirem.
func (rt *Router) handlerFor(fw string) http.Handler {
	rt.mu.RLock()
	h := rt.handlers[fw]
	rt.mu.RUnlock()
	if h != nil {
		return h
	}

	rt.mu.Lock()
	defer rt.mu.Unlock()
	if h := rt.handlers[fw]; h != nil {
		return h
	}
	dir := filepath.Join(rt.root, fw)
	info, err := os.Stat(filepath.Join(dir, "index.html"))
	if err != nil || info.IsDir() {
		return nil
	}
	h = web.NewSite(os.DirFS(dir), rt.log).Handler()
	rt.handlers[fw] = h
	if !rt.logged["serve:"+fw] {
		rt.logged["serve:"+fw] = true
		rt.logf("info", "firmware %s -> pasta %s escolhida pelo User-Agent", fw, dir)
	}
	return h
}

func (rt *Router) serveFallback(w http.ResponseWriter, r *http.Request, fw string) {
	if fw == "" {
		rt.logOnce("fb:", "debug", "sem firmware PS5 no User-Agent; a usar fallback")
	} else {
		rt.logOnce("fb:"+fw, "debug", "firmware %s sem pasta em %q; a usar fallback", fw, rt.root)
	}
	if rt.fallback == nil {
		http.NotFound(w, r)
		return
	}
	rt.fallback.ServeHTTP(w, r)
}

// ServeHTTP responde de acordo com o firmware detetado no User-Agent.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fw := rt.firmwareFor(r)
	if fw == "" || rt.root == "" {
		rt.serveFallback(w, r, fw)
		return
	}
	if info, err := os.Stat(rt.root); err != nil || !info.IsDir() {
		rt.logOnce("badroot:"+rt.root, "debug", "root %q não é uma pasta; a usar fallback", rt.root)
		rt.serveFallback(w, r, fw)
		return
	}
	h := rt.handlerFor(fw)
	if h == nil {
		rt.serveFallback(w, r, fw)
		return
	}
	h.ServeHTTP(w, r)
}

// Versions lista, por ordem, as subpastas de root com nome de versão válido
// ("major.minor") que contêm index.html.
func (rt *Router) Versions() []string {
	if rt.root == "" {
		return nil
	}
	info, err := os.Stat(rt.root)
	if err != nil || !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(rt.root)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !versionRE.MatchString(name) {
			continue
		}
		idx, err := os.Stat(filepath.Join(rt.root, name, "index.html"))
		if err != nil || idx.IsDir() {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
