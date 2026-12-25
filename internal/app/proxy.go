package app

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// proxyForRequest selects the proxy for one outbound request. It is installed
// on every transport that leaves the machine so the app honors both the
// environment and the Windows system proxy settings.
//
// net/http's default http.ProxyFromEnvironment only reads HTTP_PROXY,
// HTTPS_PROXY and NO_PROXY. Most Windows desktop users configure a proxy in
// Settings (WinINET, HKCU\...\Internet Settings) and leave those variables
// empty, so the default client dials the internet directly and fails with
// errors such as "net/http: TLS handshake timeout" on networks that only allow
// the proxy out.
func proxyForRequest(request *http.Request) (*url.URL, error) {
	// Environment variables win, matching net/http's default behavior: once any
	// of them is set the user or a wrapper script has been explicit about the
	// proxy, including which hosts NO_PROXY exempts, so the system setting is
	// not consulted.
	if envProxyConfigured() {
		return http.ProxyFromEnvironment(request)
	}
	return systemProxyURL(), nil
}

// envProxyConfigured reports whether a proxy environment variable is set. It
// mirrors the variable names http.ProxyFromEnvironment reads, in the same
// upper-case-then-lower-case order.
func envProxyConfigured() bool {
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		if strings.TrimSpace(os.Getenv(name)) != "" {
			return true
		}
	}
	return false
}

// proxyFromSystemSettings decides the proxy from the WinINET values. It is
// split out from the registry read so the decision stays testable without
// touching the user's settings.
//
// Known limitation: a PAC script (AutoConfigURL) is not evaluated. Machines
// that configure their proxy through a PAC file are treated as direct
// connections here; a PAC that is the only route out still needs
// HTTP_PROXY/HTTPS_PROXY. ProxyOverride (the per-host bypass list) is not
// applied for the same reason: the app only talks to GitHub, which is never in
// the default bypass list.
func proxyFromSystemSettings(enabled bool, server, pacURL string) *url.URL {
	if !enabled {
		return nil
	}
	if strings.TrimSpace(pacURL) != "" {
		return nil
	}
	return parseProxyServer(server)
}

// parseProxyServer converts a WinINET ProxyServer value into a proxy URL. The
// registry stores either a single address or a per-scheme list:
//
//	host:port
//	http=host:port;https=host:port
//	ftp=host:port;http=host:port;https=host:port;socks=host:port
//
// An https= entry is preferred because every endpoint the app talks to is
// HTTPS, then http=, then a bare host:port fallback. socks= entries are
// ignored: WinINET accepts a SOCKS proxy there but the value carries no hint
// about the SOCKS version, and using it as an HTTP proxy would break.
//
// The returned URL always uses the http scheme: WinINET stores no transport for
// the proxy itself and always speaks plain HTTP to it. A value that cannot be
// turned into a valid host:port dials out directly.
func parseProxyServer(value string) *url.URL {
	var httpsAddress, httpAddress, bareAddress string
	for _, entry := range strings.Split(value, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		scheme, target, perScheme := strings.Cut(entry, "=")
		if !perScheme {
			if bareAddress == "" {
				bareAddress = entry
			}
			continue
		}
		target = strings.TrimSpace(target)
		if target == "" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(scheme)) {
		case "https":
			if httpsAddress == "" {
				httpsAddress = target
			}
		case "http":
			if httpAddress == "" {
				httpAddress = target
			}
		}
	}

	address := httpsAddress
	if address == "" {
		address = httpAddress
	}
	if address == "" {
		address = bareAddress
	}
	if address == "" {
		return nil
	}
	// Some tools store the address with a scheme even though WinINET does not.
	if strings.Contains(address, "://") {
		parsed, err := url.Parse(address)
		if err != nil || parsed.Host == "" {
			return nil
		}
		address = parsed.Host
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" || port == "" {
		return nil
	}
	return &url.URL{Scheme: "http", Host: net.JoinHostPort(host, port)}
}
