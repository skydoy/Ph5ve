// Package admin serves the local control panel (default http://<ip>:8080/)
// with live status, logs and firewall exports for routers.
package admin

import (
	_ "embed"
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
	// Settings, when set, backs the panel's live settings: POST /api/settings
	// applies a change and /api/status merges the current values.
	Settings SettingsStore
	// Updater, when set, backs /api/update (check for and install a newer
	// Ph5ve release).
	Updater Updater
}

// Updater backs /api/update. Check reports the latest release and whether it
// is newer; Install downloads it and restarts into it (returning before the
// restart). Both return the panel-facing JSON shape.
type Updater interface {
	Check() (map[string]any, error)
	Install() (map[string]any, error)
}

// SettingsStore is the panel's live-settings backend (see app.settingsState).
// Snapshot returns the current values; Apply validates and applies a patch
// (a subset of those keys) and returns the new values.
type SettingsStore interface {
	Snapshot() map[string]any
	Apply(patch map[string]any) (map[string]any, error)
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
	NPGuests      bool              `json:"np_guests"`
	PSNTo         string            `json:"psn_to,omitempty"`
	Catalog       []map[string]any  `json:"catalog,omitempty"`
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
		if c := o.PayloadManager.CatalogView(); len(c) > 0 {
			st.Catalog = c
		}
	}
	if o.NP != nil {
		st.NPGuests = o.NP.AllowGuestOn()
	}
	if o.Settings != nil {
		// The settings store is the source of truth once the panel has
		// changed anything, so it overrides the static start-up values.
		sv := o.Settings.Snapshot()
		if v, ok := sv["psn_to"].(string); ok {
			st.PSNTo = v
		}
		if v, ok := sv["guests"].(bool); ok {
			st.NPGuests = v
		}
		if v, ok := sv["ip"].(string); ok && v != "" {
			st.IP = v
		}
		if v, ok := sv["mode"].(string); ok && v != "" {
			st.Mode = v
		}
		if v, ok := sv["mode_label"].(string); ok && v != "" {
			st.ModeLabel = v
		}
		if v, ok := sv["blocklists"].([]string); ok {
			st.Blocklists = v
		}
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
				writeJSONStatus(w, 400, apiErr("use POST {\"host\":\"domain\"}"))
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
				writeJSONStatus(w, 400, apiErr("use POST {\"host\":\"domain\"}"))
				return
			}
			o.Proxy.RemoveAllow(in.Host)
			writeJSONStatus(w, 200, map[string]any{"ok": true, "allowlist": o.Proxy.Allowlist()})
		})
	}
	if o.PayloadManager != nil {
		o.PayloadManager.Handler(mux)
	}
	if o.Settings != nil {
		mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				writeJSON(w, o.Settings.Snapshot())
				return
			}
			if r.Method != http.MethodPost {
				writeJSONStatus(w, http.StatusMethodNotAllowed, apiErr("use GET or POST"))
				return
			}
			var patch map[string]any
			if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&patch) != nil || patch == nil {
				writeJSONStatus(w, 400, apiErr("use POST {\"key\":value}"))
				return
			}
			view, err := o.Settings.Apply(patch)
			if err != nil {
				writeJSONStatus(w, 400, apiErr(err.Error()))
				return
			}
			writeJSONStatus(w, 200, map[string]any{"ok": true, "settings": view})
		})
	}
	if o.Updater != nil {
		mux.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
			var res map[string]any
			var err error
			switch r.Method {
			case http.MethodGet:
				res, err = o.Updater.Check()
			case http.MethodPost:
				res, err = o.Updater.Install()
			default:
				writeJSONStatus(w, http.StatusMethodNotAllowed, apiErr("use GET to check or POST to install"))
				return
			}
			if err != nil {
				writeJSONStatus(w, http.StatusBadGateway, apiErr(err.Error()))
				return
			}
			writeJSON(w, res)
		})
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

//go:embed dashboard.html
var dashboardHTML string
