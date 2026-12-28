// Package admin serves the local control panel (default http://<ip>:8080/)
// with live status, logs and firewall exports for routers.
package admin

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ph5ve/internal/dns"
	"ph5ve/internal/exports"
	"ph5ve/internal/logbus"
	"ph5ve/internal/np"
	"ph5ve/internal/payloadmanager"
	"ph5ve/internal/proxy"
	"ph5ve/internal/web"
)

// Options is the static configuration shown by the panel.
type Options struct {
	Version    string
	Mode       string
	ModeLabel  string
	IP         string
	IPs        []string
	Started    time.Time
	DNSAddr    string
	HTTPSAddr  string
	HTTPAddr   string
	AdminAddr  string
	Upstream   []string
	Blocklists []string
	Bus        *logbus.Bus
	DNS        *dns.Server
	Web        *web.Site
	Exports    exports.Options
	// NP is the OpenNP mini-hub mounted at /np/ (optional).
	NP *np.Hub
	// Proxy is the Hive Proxy (optional).
	Proxy *proxy.Server
	// ProxyAddr is the PS5-facing proxy address shown in the panel.
	ProxyAddr string
	// PayloadManager is the payload manager (optional).
	PayloadManager *payloadmanager.PayloadManager
	// PayloadDir is the directory containing payload files (relative to CWD).
	PayloadDir string
}

// Status is the JSON document returned by /api/status.
type Status struct {
	App           string            `json:"app"`
	Version       string            `json:"version"`
	Mode          string            `json:"mode"`
	ModeLabel     string            `json:"mode_label"`
	IP            string            `json:"ip"`
	IPs           []string          `json:"ips"`
	StartedAt     string            `json:"started_at"`
	UptimeSeconds int64             `json:"uptime_seconds"`
	DNSAddr       string            `json:"dns_addr"`
	HTTPSAddr     string            `json:"https_addr"`
	HTTPAddr      string            `json:"http_addr"`
	AdminAddr     string            `json:"admin_addr"`
	Upstream      []string          `json:"upstream"`
	Blocklists    []string          `json:"blocklists"`
	DNS           dns.StatsSnapshot `json:"dns"`
	Web           web.StatsSnapshot `json:"web"`
	PS5Seen       bool              `json:"ps5_seen"`
	JBServed      bool              `json:"jb_served"`
	NP            *np.Stats         `json:"np,omitempty"`
	Proxy         *proxy.Snapshot   `json:"proxy,omitempty"`
	ProxyAddr     string            `json:"proxy_addr,omitempty"`
	Payload       map[string]any    `json:"payload,omitempty"`
}

// Snapshot builds the current status document.
func (o Options) Snapshot() Status {
	st := Status{
		App:           "Ph5ve",
		Version:       o.Version,
		Mode:          o.Mode,
		ModeLabel:     o.ModeLabel,
		IP:            o.IP,
		IPs:           o.IPs,
		StartedAt:     o.Started.Format("2006-01-02 15:04:05"),
		UptimeSeconds: int64(time.Since(o.Started).Seconds()),
		DNSAddr:       o.DNSAddr,
		HTTPSAddr:     o.HTTPSAddr,
		HTTPAddr:      o.HTTPAddr,
		AdminAddr:     o.AdminAddr,
		Upstream:      o.Upstream,
		Blocklists:    o.Blocklists,
	}
	if o.DNS != nil {
		st.DNS = o.DNS.Stats.Snapshot()
		st.PS5Seen = st.DNS.Queries > 0
	}
	if o.Web != nil {
		st.Web = o.Web.Stats.Snapshot()
		st.JBServed = st.Web.OK > 0 && st.DNS.Hijacked > 0
	}
	if o.NP != nil {
		ns := o.NP.Stats()
		st.NP = &ns
	}
	if o.Proxy != nil {
		ps := o.Proxy.Snapshot(20)
		st.Proxy = &ps
		st.ProxyAddr = o.ProxyAddr
	}
	if o.PayloadManager != nil {
		st.Payload = o.PayloadManager.Snapshot()
	}
	return st
}

// Handler returns the HTTP handler of the control panel.
func Handler(o Options) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		_, _ = io.WriteString(w, dashboardHTML)
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, o.Snapshot())
	})

	mux.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		n := 150
		if raw := r.URL.Query().Get("n"); raw != "" {
			if v, err := strconv.Atoi(raw); err == nil {
				n = v
			}
		}
		if n < 1 {
			n = 1
		}
		if n > 1000 {
			n = 1000
		}
		var entries []logbus.Entry
		if o.Bus != nil {
			entries = o.Bus.Tail(n)
		}
		writeJSON(w, map[string]any{"entries": entries})
	})

	mux.HandleFunc("/api/export/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/api/export/")
		files := exports.Files(o.Exports)
		content, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		_, _ = io.WriteString(w, content)
	})

	if o.NP != nil {
		o.NP.Routes(mux, "/np/")
	}
	if o.Proxy != nil {
		mux.HandleFunc("/api/proxy", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, o.Proxy.Snapshot(80))
		})
		mux.HandleFunc("/api/proxy/mode", func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Mode string `json:"mode"`
			}
			if r.Method != http.MethodPost || json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in) != nil {
				writeJSONStatus(w, 400, apiErr("use POST {\"mode\":\"closed|open\"}"))
				return
			}
			if err := o.Proxy.SetMode(in.Mode); err != nil {
				writeJSONStatus(w, 400, apiErr(err.Error()))
				return
			}
			writeJSONStatus(w, 200, map[string]any{"ok": true, "mode": o.Proxy.Mode()})
		})
		mux.HandleFunc("/api/proxy/allow", func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Host string `json:"host"`
			}
			if r.Method != http.MethodPost || json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in) != nil {
				writeJSONStatus(w, 400, apiErr("use POST {\"host\":\"dominio\"}"))
				return
			}
			if err := o.Proxy.AddAllow(in.Host); err != nil {
				writeJSONStatus(w, 400, apiErr(err.Error()))
				return
			}
			writeJSONStatus(w, 200, map[string]any{"ok": true, "allowlist": o.Proxy.Allowlist()})
		})
		mux.HandleFunc("/api/proxy/remove", func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Host string `json:"host"`
			}
			if r.Method != http.MethodPost || json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in) != nil {
				writeJSONStatus(w, 400, apiErr("use POST {\"host\":\"dominio\"}"))
				return
			}
			o.Proxy.RemoveAllow(in.Host)
			writeJSONStatus(w, 200, map[string]any{"ok": true, "allowlist": o.Proxy.Allowlist()})
		})
	}
	if o.PayloadManager != nil {
		o.PayloadManager.Handler(mux)
	}
	return mux
}

func apiErr(msg string) map[string]string { return map[string]string{"error": msg} }

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

const dashboardHTML = `<!doctype html>
<html lang="pt">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Ph5ve</title>
<style>
  :root {
    --bg:#070b16; --panel:#0b1120; --panel2:#0e1729; --line:#183449;
    --text:#eaf3ff; --muted:#8190aa; --cyan:#21d9f3; --pink:#ff2d91;
    --green:#64f5a6; --amber:#ffc857; --red:#ff557d;
  }
  * { box-sizing:border-box; }
  body { margin:0; font-family:system-ui, "Segoe UI", Arial, sans-serif; color:var(--text);
         background:radial-gradient(ellipse at 12% 0%, #30102b55, transparent 40%),
                    radial-gradient(ellipse at 90% 12%, #063c4b55, transparent 42%),
                    linear-gradient(145deg, #050711, #070b16 55%, #050711);
         min-height:100vh; }
  body::before { content:""; display:block; height:4px; background:linear-gradient(90deg, var(--pink), var(--cyan)); }
  header { display:flex; align-items:center; justify-content:space-between; gap:12px;
           max-width:980px; margin:0 auto; padding:18px 16px 6px; }
  .brand { font-weight:800; font-size:22px; letter-spacing:.5px; }
  .brand .mark { color:var(--cyan); }
  .brand small { color:var(--muted); font-weight:600; font-size:12px; margin-left:6px; }
  .pill { padding:6px 12px; border-radius:999px; font-size:12px; font-weight:700;
          border:1px solid var(--line); background:var(--panel); white-space:nowrap; }
  .pill.offline { color:var(--green); border-color:#1d7a44; }
  .pill.firewall { color:var(--amber); border-color:#7a5a1d; }
  main { max-width:980px; margin:0 auto; padding:8px 16px 40px; display:grid; gap:14px; }
  .card { background:linear-gradient(145deg, #0c1422f2, #080d18f5); border:1px solid var(--line);
          border-radius:12px; padding:16px 18px; }
  .hero .label { color:var(--muted); font-size:12px; text-transform:uppercase; letter-spacing:1.5px; font-weight:700; }
  .hero .ip { font:800 clamp(30px, 8vw, 52px)/1.15 ui-monospace, Consolas, monospace; color:var(--cyan);
               margin:6px 0 4px; word-break:break-all; }
  .hero .sub { color:var(--muted); font-size:13px; }
  .grid { display:grid; grid-template-columns:1fr 1fr; gap:14px; }
  @media (max-width:760px) { .grid { grid-template-columns:1fr; } }
  h2 { font-size:13px; text-transform:uppercase; letter-spacing:1.4px; color:var(--muted);
       margin:0 0 10px; font-weight:800; }
  ol { margin:0; padding-left:20px; line-height:1.65; font-size:14px; }
  ol li { margin-bottom:6px; }
  b { color:var(--text); }
  .row { display:flex; align-items:center; gap:8px; font-size:13px; padding:5px 0;
         border-bottom:1px dashed #12283a; }
  .row:last-child { border-bottom:0; }
  .row .k { color:var(--muted); min-width:96px; }
  .row .v { font-family:ui-monospace, Consolas, monospace; word-break:break-all; }
  .dot { width:9px; height:9px; border-radius:50%; background:var(--muted); flex:none; }
  .dot.ok { background:var(--green); box-shadow:0 0 10px var(--green); }
  .dot.warn { background:var(--amber); }
  .dot.bad { background:var(--red); }
  .counters { display:grid; grid-template-columns:repeat(3, 1fr); gap:8px; margin-top:10px; }
  .counter { background:var(--panel2); border:1px solid var(--line); border-radius:8px; padding:8px 10px; }
  .counter .n { font:800 20px/1.2 ui-monospace, Consolas, monospace; color:var(--text); }
  .counter .c { color:var(--muted); font-size:11px; text-transform:uppercase; letter-spacing:.8px; margin-top:2px; }
  pre#logs { margin:0; background:#050a14; border:1px solid var(--line); border-radius:8px;
              padding:10px 12px; height:200px; overflow:auto; white-space:pre-wrap; word-break:break-word;
              font:12px/1.5 ui-monospace, Consolas, monospace; color:#b9c8e2; }
  .links { display:flex; flex-wrap:wrap; gap:8px; }
  .links a { color:var(--cyan); text-decoration:none; border:1px solid var(--line);
              background:var(--panel2); padding:8px 12px; border-radius:8px; font-size:13px; font-weight:600; }
  .links a:hover { border-color:var(--cyan); }
  .note { color:var(--muted); font-size:12px; line-height:1.55; margin-top:8px; }
  .banner { display:none; padding:10px 12px; border-radius:8px; font-weight:700; font-size:13px; }
  .banner.ok { display:block; background:#0d3a22; border:1px solid #1d7a44; color:var(--green); }
  .pm-btn { display:inline-block; text-decoration:none; color:var(--text); border:1px solid var(--line);
            background:var(--panel2); padding:8px 12px; border-radius:8px; font-size:13px; font-weight:700;
            margin:0 8px 8px 0; }
  .pm-btn:hover { border-color:var(--cyan); }
  .pm-btn.on { border-color:var(--cyan); color:var(--cyan); box-shadow:0 0 0 1px var(--cyan) inset; }
  .chipx { display:inline-flex; align-items:center; gap:6px; background:var(--panel2); border:1px solid var(--line);
           border-radius:999px; padding:4px 10px; font-size:12px; font-family:ui-monospace, Consolas, monospace;
           margin:0 6px 6px 0; }
  .chipx b { color:var(--pink); cursor:pointer; font-size:14px; line-height:1; }
  table.flows { width:100%; border-collapse:collapse; margin-top:10px; font-size:12px; }
  table.flows td { padding:4px 6px; border-bottom:1px dashed #12283a; font-family:ui-monospace, Consolas, monospace;
                   white-space:nowrap; }
  table.flows td.host { max-width:240px; overflow:hidden; text-overflow:ellipsis; }
  .okt { color:var(--green); }
  .blk { color:var(--red); }
</style>
</head>
<body>
<header>
  <div class="brand"><span class="mark">◈</span> Ph5ve <small id="version">v…</small></div>
  <div class="pill" id="mode-pill">a ligar…</div>
</header>
<main>
  <section class="card hero">
    <div class="label">IP para a PS5 · DNS primário</div>
    <div class="ip" id="ip">…</div>
    <div class="sub" id="sub">A abrir a configuração…</div>
  </section>

  <div id="banner" class="banner ok">Jailbreak servido à PS5. Se o painel de Logs da consola não avançar, fecha e volta a abrir o Guia do Utilizador.</div>

  <section class="grid">
    <div class="card">
      <h2>Na PS5</h2>
      <ol>
        <li><b>Definições → Rede → Configurar ligação à Internet</b> → edita a tua ligação.</li>
        <li><b>DNS primário</b> = o IP acima. <b>DNS secundário</b> = vazio.</li>
        <li>Guarda e vai a <b>Definições → Guia do Utilizador</b>.</li>
        <li>O jailbreak abre sozinho. Espera pelo painel de Logs da PS5.</li>
      </ol>
      <div class="note">Só para consoles que sejam tuas. Não atualizes o firmware da PS5.</div>
    </div>

    <div class="card">
      <h2>Estado</h2>
      <div class="row"><span class="dot" id="dot-dns"></span><span class="k">DNS</span><span class="v" id="dns-addr">…</span></div>
      <div class="row"><span class="dot" id="dot-https"></span><span class="k">HTTPS (JB)</span><span class="v" id="https-addr">…</span></div>
      <div class="row"><span class="dot" id="dot-ps5"></span><span class="k">PS5</span><span class="v" id="ps5-state">à espera…</span></div>
      <div class="row"><span class="dot" id="dot-jb"></span><span class="k">Jailbreak</span><span class="v" id="jb-state">à espera…</span></div>
      <div class="row"><span class="dot ok"></span><span class="k">Painel</span><span class="v" id="admin-addr">…</span></div>
      <div class="counters">
        <div class="counter"><div class="n" id="c-queries">0</div><div class="c">DNS</div></div>
        <div class="counter"><div class="n" id="c-hijacked">0</div><div class="c">Guia → JB</div></div>
        <div class="counter"><div class="n" id="c-blocked">0</div><div class="c">Bloqueados</div></div>
        <div class="counter"><div class="n" id="c-forwarded">0</div><div class="c">Reencaminhados</div></div>
        <div class="counter"><div class="n" id="c-requests">0</div><div class="c">Pedidos HTTPS</div></div>
        <div class="counter"><div class="n" id="c-up">0s</div><div class="c">Ligado há</div></div>
      </div>
    </div>
  </section>

  <section class="card">
    <h2>Registo em tempo real</h2>
    <pre id="logs">(sem registos ainda)</pre>
  </section>

  <section class="card" id="np-card" style="display:none">
    <h2>OpenNP · Play-Mesh (rede comunitária)</h2>
    <div class="row"><span class="dot ok"></span><span class="k">Mini-hub</span><span class="v" id="np-state">a iniciar…</span></div>
    <div class="counters">
      <div class="counter"><div class="n" id="np-users">0</div><div class="c">Contas</div></div>
      <div class="counter"><div class="n" id="np-online">0</div><div class="c">Online</div></div>
      <div class="counter"><div class="n" id="np-rooms">0</div><div class="c">Lobbies</div></div>
    </div>
    <div class="links" style="margin-top:10px"><a href="/np/" target="_blank" rel="noopener">Abrir o OpenNP</a></div>
    <div class="note">Contas, presença, lobbies e signaling WebRTC (fase 0/1 do OpenNP). Os pares do jogo falam diretamente entre si; o hub só troca candidatos.</div>
  </section>

  <section class="card" id="payload-card" style="display:none">
    <h2>Payload Manager</h2>
    <div class="row">
      <div class="k">Payloads carregados</div>
      <div class="v" id="payload-count">0</div>
    </div>
    <div id="payload-list" style="margin-top:10px"></div>
    <div class="row" style="margin-top:15px">
      <div class="k">Enviar para a PS5 (porta 9021)</div>
    </div>
    <div class="links" style="margin-top:8px">
      <input id="payload-ip" placeholder="IP da PS5 (ex.: 192.168.1.50)" style="flex:1; min-width:180px; background:var(--panel2); border:1px solid var(--line); color:var(--text); border-radius:8px; padding:8px 10px; font-size:13px; font-family:ui-monospace, Consolas, monospace;">
    </div>
    <div class="note">Envia o ELF para o loader da consola (TCP 9021), estilo payload sender. O envio só funciona quando a PS5 está à espera de payload.</div>
    <div class="row" style="margin-top:15px">
      <div class="k">Upload de novo payload</div>
    </div>
    <div id="payload-upload" style="margin-top:10px">
      <input type="file" id="payload-file" accept=".elf,.bin,.dat,.txt,.json,.png,.jpg,.jpeg,.svg,.css,.js,.mjs">
      <button class="pm-btn" id="payload-upload-btn" style="margin-top:8px">Upload</button>
      <span id="payload-msg" class="note" style="margin-left:8px"></span>
    </div>
  </section>

  <section class="card" id="proxy-card" style="display:none">
    <h2>Hive Proxy · tráfego da PS5</h2>
    <div class="row"><span class="dot ok"></span><span class="k">Política</span><span class="v" id="px-mode">…</span></div>
    <div style="margin-top:10px">
      <a class="pm-btn" id="px-closed" href="#">Colmeia fechada</a>
      <a class="pm-btn" id="px-open" href="#">Abrir tudo (menos bloqueio)</a>
    </div>
    <div class="counters" style="grid-template-columns:repeat(4, 1fr)">
      <div class="counter"><div class="n" id="px-total">0</div><div class="c">Ligações</div></div>
      <div class="counter"><div class="n" id="px-allowed">0</div><div class="c">Permitidas</div></div>
      <div class="counter"><div class="n" id="px-blocked">0</div><div class="c">Bloqueadas</div></div>
      <div class="counter"><div class="n" id="px-active">0</div><div class="c">Ativas</div></div>
    </div>
    <div class="note" style="margin-top:12px">Allowlist da colmeia fechada (um domínio cobre também os subdomínios):</div>
    <div id="px-allow" style="margin-top:6px"></div>
    <div class="links" style="margin-top:8px">
      <input id="px-host" placeholder="ex.: accounts.playstation.com" style="flex:1; min-width:180px; background:var(--panel2); border:1px solid var(--line); color:var(--text); border-radius:8px; padding:8px 10px; font-size:13px; font-family:ui-monospace, Consolas, monospace;">
      <a class="pm-btn" id="px-add" href="#" style="margin:0">Adicionar</a>
    </div>
    <div class="note">Na PS5: <b>Definições → Rede → Configurar ligação à Internet → Avançadas → Servidor proxy</b> = <span id="px-addr">IP:8088</span>. O tráfego HTTP/HTTPS da PS5 passa pelo hive; nada é desencriptado.</div>
    <table class="flows">
      <tbody id="px-flows"></tbody>
    </table>
  </section>

  <section class="card">
    <h2>Firewall para router / outros aparelhos</h2>
    <div class="links">
      <a href="/api/export/dnsmasq.conf" download>dnsmasq.conf</a>
      <a href="/api/export/adguard-home.txt" download>AdGuard Home</a>
      <a href="/api/export/hosts.txt" download>hosts / Pi-hole</a>
      <a href="/api/export/lg-tv-hosts.txt" download>TV LG (hosts)</a>
    </div>
    <div class="note">Ficheiros prontos a colar no router ou no bloqueador de DNS, para manter a PS5 (e a TV LG) protegida mesmo quando este dispositivo está desligado.</div>
  </section>
</main>

<script>
(function () {
  var $ = function (id) { return document.getElementById(id); };
  var lastLogs = "";
  function esc(v) { return String(v == null ? "" : v).replace(/[<>&"]/g, ""); }
  function post(path, body) {
    return fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) })
      .then(function (r) { return r.json(); });
  }
  function fmtDuration(sec) {
    sec = Math.floor(sec || 0);
    if (sec < 60) return sec + "s";
    if (sec < 3600) return Math.floor(sec / 60) + "m " + (sec % 60) + "s";
    return Math.floor(sec / 3600) + "h " + Math.floor((sec % 3600) / 60) + "m";
  }
  async function tick() {
    try {
      var s = await (await fetch("/api/status", { cache: "no-store" })).json();
      $("version").textContent = "v" + s.version;
      $("ip").textContent = s.ip;
      $("mode-pill").textContent = s.mode_label;
      $("mode-pill").className = "pill " + s.mode;
      $("dns-addr").textContent = s.dns_addr;
      $("https-addr").textContent = s.https_addr;
      $("admin-addr").textContent = s.admin_addr;
      $("dot-dns").className = "dot ok";
      $("dot-https").className = "dot ok";
      $("dot-ps5").className = "dot " + (s.ps5_seen ? "ok" : "warn");
      $("dot-jb").className = "dot " + (s.jb_served ? "ok" : "warn");
      $("ps5-state").textContent = s.ps5_seen ? "detetada (" + s.dns.queries + " pedidos DNS)" : "à espera da PS5…";
      $("jb-state").textContent = s.jb_served ? "servido (" + s.web.ok + " ficheiros)" : "à espera…";
      $("banner").style.display = s.jb_served ? "block" : "none";
      $("c-queries").textContent = s.dns.queries;
      $("c-hijacked").textContent = s.dns.hijacked;
      $("c-blocked").textContent = s.dns.blocked;
      $("c-forwarded").textContent = s.dns.forwarded;
      $("c-requests").textContent = s.web.requests;
      $("c-up").textContent = fmtDuration(s.uptime_seconds);
      if (s.payload) {
        $("payload-card").style.display = "block";
      }
      if (s.np) {
        $("np-card").style.display = "block";
        $("np-state").textContent = "OpenNP " + s.np.version + " ativo em /np/";
        $("np-users").textContent = s.np.users;
        $("np-online").textContent = s.np.online;
        $("np-rooms").textContent = s.np.rooms;
      }
      if (s.proxy) {
        $("proxy-card").style.display = "block";
        var px = s.proxy.stats || {};
        $("px-mode").textContent = px.mode === "open"
          ? "aberto (exceto lista de bloqueio)"
          : "colmeia fechada (só hive/OpenNP + allowlist)";
        $("px-closed").className = "pm-btn" + (px.mode !== "open" ? " on" : "");
        $("px-open").className = "pm-btn" + (px.mode === "open" ? " on" : "");
        $("px-total").textContent = px.total;
        $("px-allowed").textContent = px.allowed;
        $("px-blocked").textContent = px.blocked;
        $("px-active").textContent = px.active;
        $("px-addr").textContent = s.proxy_addr || "IP:8088";
        var al = s.proxy.allowlist || [];
        $("px-allow").innerHTML = al.length
          ? al.map(function (h) {
              return '<span class="chipx">' + esc(h) + '<b data-h="' + esc(h) + '">×</b></span>';
            }).join("")
          : '<span class="note">(vazia)</span>';
        var fl = s.proxy.flows || [];
        $("px-flows").innerHTML = fl.map(function (f) {
          var ok = f.verdict === "allowed";
          return "<tr><td>" + esc(f.start) + "</td><td>" + esc(f.proto) + "</td><td>" +
            esc(f.host) + ":" + esc(f.port) + "</td><td class=\"" + (ok ? "okt" : "blk") + "\">" +
            (ok ? "permitido" : "bloqueado") + "</td><td>" + esc(f.reason) + "</td><td>" +
            esc(f.bytes_down) + "</td></tr>";
        }).join("") || '<tr><td colspan="6" style="color:var(--muted)">(sem fluxos ainda)</td></tr>';
      }
      $("sub").textContent = s.mode === "offline"
        ? "Modo offline: a PS5 só fala com este aparelho; não há internet nem atualizações."
        : "Modo firewall: a PS5 mantém internet, mas os servidores de atualização estão bloqueados.";
      var l = await (await fetch("/api/logs?n=120", { cache: "no-store" })).json();
      var text = (l.entries || []).map(function (e) {
        return e.time + " [" + e.source + "] " + e.message;
      }).join("\n") || "(sem registos ainda)";
      if (text !== lastLogs) {
        lastLogs = text;
        $("logs").textContent = text;
        $("logs").scrollTop = $("logs").scrollHeight;
      }
    } catch (err) {
      $("sub").textContent = "Sem ligação ao Ph5ve (" + err + ")";
    }
  }
  if ($("px-closed") && $("px-open") && $("px-add") && $("px-allow") && $("px-host")) {
    $("px-closed").addEventListener("click", function (e) {
      e.preventDefault();
      post("/api/proxy/mode", { mode: "closed" }).then(tick, function () {});
    });
    $("px-open").addEventListener("click", function (e) {
      e.preventDefault();
      post("/api/proxy/mode", { mode: "open" }).then(tick, function () {});
    });
    $("px-add").addEventListener("click", function (e) {
      e.preventDefault();
      var h = ($("px-host").value || "").trim();
      if (!h) return;
      post("/api/proxy/allow", { host: h }).then(function () { $("px-host").value = ""; tick(); }, function () {});
    });
    $("px-allow").addEventListener("click", function (e) {
      var t = e.target;
      if (t && t.tagName === "B" && t.getAttribute("data-h")) {
        post("/api/proxy/remove", { host: t.getAttribute("data-h") }).then(tick, function () {});
      }
    });
  }

  // Payload Manager UI
  if ($("payload-card") && $("payload-list") && $("payload-upload") && $("payload-file") && $("payload-upload-btn")) {
    var payloadMsg = function (t) { var el = $("payload-msg"); if (el) el.textContent = t || ""; };
    async function loadPayloads() {
      try {
        var s = await (await fetch("/api/payloads", { cache: "no-store" })).json();
        var payloads = s.payloads || [];
        if ($("payload-count")) $("payload-count").textContent = String(payloads.length);
        var listHtml = '';
        for (var i = 0; i < payloads.length; i++) {
          var p = payloads[i];
          listHtml += '<div style="background:var(--panel2); border:1px solid var(--line); border-radius:8px; padding:12px; margin-bottom:10px">';
          listHtml += '<div style="font-weight:700; color:var(--text); margin-bottom:6px">' + esc(p.name) + '</div>';
          listHtml += '<div style="color:var(--muted); font-size:12px">Ficheiro: ' + esc(p.file) + (p.size > 0 ? ' · ' + (p.size / 1024 | 0) + ' KB' : '') + '</div>';
          listHtml += '<div style="margin-top:8px; display:flex; gap:8px; flex-wrap:wrap">';
          listHtml += '<a class="pm-btn" style="margin:0" href="/api/payloads/' + encodeURIComponent(p.file) + '" target="_blank" rel="noopener">Abrir</a>';
          listHtml += '<button class="pm-btn" style="margin:0" data-send="' + esc(p.name) + '">Enviar p/ PS5</button>';
          listHtml += '<button class="pm-btn" style="margin:0; border-color:#5a1d2a; color:#ffb3c2" data-name="' + esc(p.name) + '">Remover</button>';
          listHtml += '</div></div>';
        }
        $('payload-list').innerHTML = payloads.length > 0 ? listHtml : '<span class="note">(nenhum payload carregado)</span>';
      } catch (err) {
        $('payload-list').innerHTML = '<span class="note">Erro ao carregar payloads</span>';
      }
    }

    $('payload-upload-btn').addEventListener('click', function() {
      var file = $('payload-file').files[0];
      if (!file) { payloadMsg('Seleciona um ficheiro.'); return; }
      var formData = new FormData();
      formData.append('payload', file);
      payloadMsg('A carregar…');
      fetch('/api/payloads', { method: 'POST', body: formData })
        .then(function(r) { return r.json(); })
        .then(function(data) {
          if (data.ok) {
            $('payload-file').value = '';
            payloadMsg('Carregado: ' + (data.name || 'ok'));
            loadPayloads();
          } else {
            payloadMsg('Erro: ' + (data.error || 'unknown error'));
          }
        })
        .catch(function(err) { payloadMsg('Erro de rede: ' + err.message); });
    });

    // Handle remove/send buttons (DELETE ?name= ; POST /api/payloads/send {name,ip})
    $('payload-list').addEventListener('click', function(e) {
      var btn = (e.target && e.target.closest) ? e.target.closest('[data-name],[data-send]') : null;
      if (!btn) return;
      var del = btn.getAttribute('data-name');
      var sendName = btn.getAttribute('data-send');
      if (del) {
        if (!confirm('Remover "' + del + '"?')) return;
        fetch('/api/payloads?name=' + encodeURIComponent(del), { method: 'DELETE' })
          .then(function(r) { return r.json(); })
          .then(function(data) { if (data.ok) { payloadMsg('Removido: ' + del); loadPayloads(); } else { payloadMsg('Erro: ' + (data.error || 'erro')); } })
          .catch(function(err) { payloadMsg('Erro de rede: ' + err.message); });
        return;
      }
      if (sendName) {
        var ip = ($('payload-ip') && $('payload-ip').value || '').trim();
        if (!ip) { payloadMsg('Indica o IP da PS5 antes de enviar.'); return; }
        payloadMsg('A enviar "' + sendName + '" para ' + ip + ':9021…');
        post('/api/payloads/send', { name: sendName, ip: ip })
          .then(function(data) {
            if (data && data.ok) payloadMsg('Enviado: ' + data.bytes + ' bytes para ' + ip + ':9021');
            else payloadMsg('Erro: ' + ((data && data.error) || 'falha no envio'));
          })
          .catch(function(err) { payloadMsg('Erro: ' + err.message); });
      }
    });

    loadPayloads();
  }

  tick();
  setInterval(tick, 2000);
})();
</script>
</body>
</html>
`
