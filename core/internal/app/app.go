package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ph5ve/internal/admin"
	"ph5ve/internal/data"
	"ph5ve/internal/dns"
	"ph5ve/internal/exports"
	"ph5ve/internal/fwrouter"
	"ph5ve/internal/logbus"
	"ph5ve/internal/np"
	"ph5ve/internal/payloadmanager"
	"ph5ve/internal/proxy"
	"ph5ve/internal/updater"
	"ph5ve/internal/web"
	"ph5ve/internal/webroot"
)

func proxyModeLabel(mode string) string {
	if mode == "open" {
		return "open, except the blocklist"
	}
	return "closed hive: blocks everything, allows hive/OpenNP + allowlist"
}

// ModeLabel is the human-readable mode name shown in the panel and banner.
func ModeLabel(mode string) string {
	if mode == "firewall" {
		return "firewall (internet on, updates blocked)"
	}
	return "offline (no internet on the PS5)"
}

// buildRules turns the configuration into the DNS decision table and returns
// the names of the blocklists that were actually loaded.
// buildRules turns the configuration into the DNS decision table. When
// psnTo is "opennp" and the "all" list is on, the PlayStation/Sony domains are
// redirected to the local box (OpenNP) instead of being blocked.
func buildRules(cfg Config, advertise, psnTo string) (*dns.Rules, []string) {
	block := []string{}
	redirect := []string{}
	lists := []string{}
	for _, name := range cfg.Blocklists {
		switch name {
		case "updates":
			block = append(block, data.Lines(data.BlocklistUpdates)...)
			lists = append(lists, "updates")
		case "all":
			if psnTo == "opennp" {
				redirect = append(redirect, data.Lines(data.BlocklistAll)...)
			} else {
				block = append(block, data.Lines(data.BlocklistAll)...)
			}
			lists = append(lists, "all")
		case "lg-tv":
			block = append(block, data.Lines(data.BlocklistLGTV)...)
			lists = append(lists, "lg-tv")
		}
	}
	if len(lists) == 0 {
		lists = []string{"none"}
	}
	return &dns.Rules{
		HijackIP: net.ParseIP(advertise),
		Hijack:   data.Lines(data.Hijack),
		Block:    block,
		Redirect: redirect,
	}, lists
}

// Run starts every enabled server and blocks until ctx is cancelled. It
// returns nil after a clean shutdown, or a human-readable error when a
// required port could not be opened.
func Run(ctx context.Context, cfg Config, version string) error {
	bus := logbus.New(800, os.Stdout)
	bus.Add("APP", "info", "Ph5ve %s starting", version)
	// Replace a previous Ph5ve of ours that is still holding the ports.
	claimSingleInstance(func(format string, args ...any) { bus.Add("APP", "info", format, args...) })

	// Saved panel settings override the start-up config so changes survive a
	// restart. A missing or bad file is ignored (defaults from cfg/flags).
	const settingsPath = "ph5ve-settings.json"
	psnTo := "block"
	if sf, err := loadSettingsFile(settingsPath); err == nil {
		applySettingsFile(&cfg, sf)
		if sf.PSNTo != "" {
			psnTo = sf.PSNTo
		}
		bus.Add("APP", "info", "loaded saved panel settings from %s", settingsPath)
	}

	cands := DetectIPs()
	ips := make([]string, 0, len(cands))
	for _, c := range cands {
		ips = append(ips, c.IP)
	}
	advertise := ResolveAdvertiseIP(cfg.IP, cands)
	rules, lists := buildRules(cfg, advertise, psnTo)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// --- DNS -------------------------------------------------------------
	var dnsSrv *dns.Server
	dnsAddr := ""
	if cfg.DNSPort > 0 {
		dnsSrv = dns.NewServer(dns.Mode(cfg.Mode), rules, cfg.Upstream, 2*time.Second, bus)
		dnsSrv.NullIP = cfg.NullIP
		l, err := dnsSrv.Listen(runCtx, fmt.Sprintf("0.0.0.0:%d", cfg.DNSPort))
		if err != nil {
			return fmt.Errorf("could not open the DNS server on port %d: %v\n"+
				"Another program may be using this port (or permission is missing). "+
				"Close it and try again; on Linux you can use: sudo setcap cap_net_bind_service=+ep ./ph5ve", cfg.DNSPort, err)
		}
		dnsAddr = l.UDPAddr().String()
		bus.Add("DNS", "info", "listening on %s (UDP+TCP)", dnsAddr)
	}

	// --- Hive Proxy -----------------------------------------------------
	var proxySrv *proxy.Server
	var err error
	proxyAddr := ""
	if cfg.ProxyPort > 0 {
		proxySrv, err = proxy.New(proxy.Config{
			Mode:    cfg.ProxyMode,
			Allow:   cfg.ProxyAllow,
			Block:   rules.Block,
			Log:     bus,
			Timeout: 15 * time.Second,
			LocalIP: func() []net.IP {
				ips := []net.IP{net.ParseIP(advertise)}
				for _, c := range DetectIPs() {
					if ip := net.ParseIP(c.IP); ip != nil {
						ips = append(ips, ip)
					}
				}
				return ips
			},
		})
		if err != nil {
			return err
		}
		paddr, perr := proxySrv.Start(runCtx, fmt.Sprintf("0.0.0.0:%d", cfg.ProxyPort))
		if perr != nil {
			return fmt.Errorf("could not open the Hive Proxy on port %d: %v", cfg.ProxyPort, perr)
		}
		proxyAddr = paddr.String()
		bus.Add("PROXY", "info", "Hive Proxy listening on %s (%s)", proxyAddr, proxyModeLabel(cfg.ProxyMode))
	}

	// --- HTTPS jailbreak site ------------------------------------------
	var siteFS fs.FS
	var siteHandler http.Handler
	var site *web.Site
	siteLabel := "built-in HenKatio (PS5 14.00–14.42)"
	if cfg.JBUrl != "" {
		u, perr := url.Parse(cfg.JBUrl)
		if perr != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("invalid external jailbreak URL: %q (use http:// or https://)", cfg.JBUrl)
		}
		rp := httputil.NewSingleHostReverseProxy(u)
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
			bus.Add("HTTPS", "warn", "external host %s: %v", cfg.JBUrl, e)
			http.Error(w, "external jailbreak host unavailable", http.StatusBadGateway)
		}
		siteHandler = rp
		siteLabel = "external URL: " + cfg.JBUrl
		bus.Add("HTTPS", "info", "forwarding the jailbreak to %s", cfg.JBUrl)
	} else if cfg.JBDir != "" {
		info, statErr := os.Stat(cfg.JBDir)
		if statErr != nil || !info.IsDir() {
			return fmt.Errorf("invalid external jailbreak folder %q: folder does not exist", cfg.JBDir)
		}
		// Flat folder with index.html = default handler; per-firmware
		// subfolders (<dir>/<version>/index.html) are picked by fwrouter
		// from the PS5 User-Agent (14.22, 13.60, ...).
		var fallback http.Handler
		if fi, e := os.Stat(filepath.Join(cfg.JBDir, "index.html")); e == nil && !fi.IsDir() {
			fallback = web.NewSite(os.DirFS(cfg.JBDir), bus).Handler()
		}
		rt := fwrouter.New(cfg.JBDir, fallback, bus)
		versions := rt.Versions()
		if fallback == nil && len(versions) == 0 {
			return fmt.Errorf("invalid external jailbreak folder %q: index.html or <version>/index.html subfolders are missing", cfg.JBDir)
		}
		siteHandler = rt
		if len(versions) > 0 {
			siteLabel = fmt.Sprintf("external folder: %s (by version: %s)", cfg.JBDir, strings.Join(versions, ", "))
		} else {
			siteLabel = "external page: " + cfg.JBDir
		}
		bus.Add("HTTPS", "info", "serving external jailbreak from %s (versions: %v)", cfg.JBDir, versions)
	} else {
		siteFS, err = webroot.JB()
		if err != nil {
			return fmt.Errorf("could not load the built-in jailbreak page: %w", err)
		}
		site = web.NewSite(siteFS, bus)
		siteHandler = site.Handler()
	}
	certPEM, keyPEM := webroot.CertPEM(), webroot.KeyPEM()
	if len(certPEM) == 0 || len(keyPEM) == 0 {
		return errors.New("built-in TLS certificate is missing (run build/build.ps1 or build/build.sh before compiling)")
	}
	tlsCfg, err := web.TLSConfig(certPEM, keyPEM)
	if err != nil {
		return err
	}
	var httpsSrv *http.Server
	httpsAddr := ""
	if cfg.HTTPSPort > 0 {
		ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", cfg.HTTPSPort))
		if err != nil {
			return fmt.Errorf("could not open the HTTPS server on port %d: %v\n"+
				"Another program may be using this port (or permission is missing).", cfg.HTTPSPort, err)
		}
		httpsSrv = &http.Server{
			Handler:           siteHandler,
			ReadHeaderTimeout: 10 * time.Second,
		}
		httpsAddr = ln.Addr().String()
		bus.Add("HTTPS", "info", "listening on %s", httpsAddr)
		go func() {
			err := httpsSrv.Serve(tls.NewListener(ln, tlsCfg))
			if err != nil && !errors.Is(err, http.ErrServerClosed) && runCtx.Err() == nil {
				bus.Add("HTTPS", "error", "HTTPS server stopped: %v", err)
				cancel()
			}
		}()
	}

	// --- HTTP -> HTTPS redirect (optional) ------------------------------
	var httpSrv *http.Server
	httpAddr := ""
	if cfg.HTTPPort > 0 {
		ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", cfg.HTTPPort))
		if err != nil {
			bus.Add("HTTP", "warn", "port %d unavailable (%v); the HTTP→HTTPS redirect stays off", cfg.HTTPPort, err)
		} else {
			httpSrv = &http.Server{
				Handler:           web.RedirectHandler(bus, cfg.HTTPSPort),
				ReadHeaderTimeout: 10 * time.Second,
			}
			httpAddr = ln.Addr().String()
			bus.Add("HTTP", "info", "listening on %s (redirects to HTTPS)", httpAddr)
			go func() { _ = httpSrv.Serve(ln) }()
		}
	}

	// --- Admin panel ----------------------------------------------------
	var adminSrv *http.Server
	adminDisplay := ""
	adminListen := ""
	npDisplay := ""
	var npHub *np.Hub
	if cfg.AdminPort > 0 {
		ln, adminPort, err := listenPanel(cfg.AdminPort)
		if err != nil {
			bus.Add("ADMIN", "warn", "panel unavailable on port %d (%v); the jailbreak keeps working", cfg.AdminPort, err)
		} else {
			if adminPort != cfg.AdminPort {
				bus.Add("ADMIN", "warn", "port %d is busy (another program?); the panel is on %d instead", cfg.AdminPort, adminPort)
			}
			adminListen = ln.Addr().String()
			adminDisplay = fmt.Sprintf("%s:%d", advertise, adminPort)
			if cfg.NP {
				npHub, err = np.New(np.Config{
					PublicURL:  "http://" + adminDisplay + "/np/",
					StateDir:   cfg.NPStateDir,
					AllowGuest: cfg.NPAllowGuest,
				})
				if err != nil {
					bus.Add("NP", "warn", "OpenNP did not start (%v); everything else keeps running", err)
					npHub = nil
				} else {
					npDisplay = fmt.Sprintf("http://%s/np/", adminDisplay)
					bus.Add("NP", "info", "OpenNP %s at %s (guests: %v)", np.Version, npDisplay, cfg.NPAllowGuest)
				}
			}
			// --- Payload Manager -------------------------------------------------
			filesDir := "files"
			if cfg.JBDir != "" {
				filesDir = cfg.JBDir
			}
			pm := payloadmanager.New(filesDir)
			bus.Add("PAYLOAD", "info", "Payload Manager enabled in folder %s", filesDir)
			opts := admin.Options{
				Version:        version,
				Mode:           cfg.Mode,
				ModeLabel:      ModeLabel(cfg.Mode),
				IP:             advertise,
				IPs:            ips,
				Started:        time.Now(),
				DNSAddr:        dnsAddr,
				HTTPSAddr:      httpsAddr,
				HTTPAddr:       httpAddr,
				AdminAddr:      adminDisplay,
				Upstream:       cfg.Upstream,
				Blocklists:     lists,
				Bus:            bus,
				DNS:            dnsSrv,
				Web:            site,
				Exports:        exports.Default(advertise),
				NP:             npHub,
				Proxy:          proxySrv,
				PayloadManager: pm,
				PayloadDir:     filesDir,
			}
			if proxySrv != nil {
				opts.ProxyAddr = fmt.Sprintf("%s:%d", advertise, cfg.ProxyPort)
			}
			opts.Updater = updater.New("skydoy/Ph5ve", version, func(level, format string, args ...any) {
				bus.Add("UPDATE", level, format, args...)
			})
			opts.Settings = &settingsState{
				path:     settingsPath,
				updates:  hasList(cfg.Blocklists, "updates"),
				all:      hasList(cfg.Blocklists, "all"),
				lgtv:     hasList(cfg.Blocklists, "lg-tv"),
				internet: cfg.Mode == "firewall",
				guests:   cfg.NPAllowGuest,
				ip:       advertise,
				psnTo:    psnTo,
				dnsSrv:   dnsSrv,
				proxySrv: proxySrv,
				npHub:    npHub,
				ips:      ips,
			}
			adminSrv = &http.Server{
				Handler:           admin.Handler(opts),
				ReadHeaderTimeout: 10 * time.Second,
			}
			bus.Add("ADMIN", "info", "panel at http://%s/ (listening on %s)", adminDisplay, adminListen)
			writeStatus(fmt.Sprintf("http://localhost:%d/", adminPort))
			go func() { _ = adminSrv.Serve(ln) }()
		}
	}

	fmt.Print(banner(cfg, version, advertise, cands, dnsAddr, httpsAddr, httpAddr, adminDisplay, npDisplay, proxyAddr, siteLabel))

	<-runCtx.Done()
	clearStatus()

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelShutdown()
	if httpsSrv != nil {
		_ = httpsSrv.Shutdown(shutdownCtx)
	}
	if httpSrv != nil {
		_ = httpSrv.Shutdown(shutdownCtx)
	}
	if adminSrv != nil {
		_ = adminSrv.Shutdown(shutdownCtx)
	}
	if npHub != nil {
		_ = npHub.Close()
	}
	bus.Add("APP", "info", "Ph5ve stopped")
	return nil
}

func banner(cfg Config, version, advertise string, cands []Candidate, dnsAddr, httpsAddr, httpAddr, adminDisplay, npDisplay, proxyAddr, siteLabel string) string {
	lines := []string{
		"",
		"============================================================",
		fmt.Sprintf("  Ph5ve %s - offline jailbreak + firewall for PS5", version),
		"============================================================",
		fmt.Sprintf("  IP for the PS5  : %s", advertise),
		fmt.Sprintf("  Mode            : %s", ModeLabel(cfg.Mode)),
	}
	if dnsAddr != "" {
		lines = append(lines, fmt.Sprintf("  DNS             : %s (UDP+TCP)", dnsAddr))
	} else {
		lines = append(lines, "  DNS             : off")
	}
	if httpsAddr != "" {
		lines = append(lines, fmt.Sprintf("  HTTPS (JB)      : %s", httpsAddr))
	} else {
		lines = append(lines, "  HTTPS (JB)      : off")
	}
	if httpAddr != "" {
		lines = append(lines, fmt.Sprintf("  HTTP->HTTPS     : %s", httpAddr))
	}
	if adminDisplay != "" {
		lines = append(lines, fmt.Sprintf("  Panel           : http://%s/", adminDisplay))
	}
	if npDisplay != "" {
		lines = append(lines, fmt.Sprintf("  OpenNP          : %s", npDisplay))
	}
	if proxyAddr != "" {
		lines = append(lines, fmt.Sprintf("  Hive Proxy      : %s  (%s)", proxyAddr, proxyModeLabel(cfg.ProxyMode)))
	}
	lines = append(lines, fmt.Sprintf("  Jailbreak       : %s", siteLabel))
	if len(cands) > 1 {
		var other []string
		for _, c := range cands[1:] {
			other = append(other, fmt.Sprintf("%s (%s)", c.IP, c.Name))
		}
		lines = append(lines,
			fmt.Sprintf("  Other IPs       : %s", strings.Join(other, ", ")),
			"                    (if the PS5 cannot reach this IP, use -ip <other IPv4>)",
		)
	}
	lines = append(lines,
		"",
		"  ON THE PS5",
		"   1. Settings > Network > Settings > Set Up Internet Connection > your network > Advanced Settings",
		fmt.Sprintf("   2. DNS = Manual   |   Primary DNS = %s   |   Secondary DNS = empty", advertise),
		"   3. Save and open: Settings > User's Guide, Health and Safety, and Other Information > User's Guide",
		"      (the jailbreak opens automatically)",
	)
	if proxyAddr != "" {
		lines = append(lines, fmt.Sprintf("   4. Network > Advanced Settings > Proxy Server = %s : %d  (all traffic goes through the hive)", advertise, cfg.ProxyPort))
	}
	lines = append(lines,
		"============================================================",
		"",
	)
	return strings.Join(lines, "\n")
}
