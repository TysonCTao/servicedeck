//go:build !windows

package app

import "net/url"

// systemProxyURL reports no system proxy. The other supported platforms
// configure proxies through the environment variables that proxyForRequest
// already honors.
func systemProxyURL() *url.URL {
	return nil
}
