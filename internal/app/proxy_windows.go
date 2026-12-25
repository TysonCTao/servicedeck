//go:build windows

package app

import (
	"net/url"

	"golang.org/x/sys/windows/registry"
)

// proxyRegistryPath is the WinINET settings key that the Windows proxy dialog,
// Internet Explorer and Edge all write. It is user scoped, so no elevation is
// needed to read it.
const proxyRegistryPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// systemProxyURL returns the proxy configured in the Windows system settings,
// or nil when the machine should dial out directly. Any failure to read the
// settings means "no proxy": a proxy the app cannot parse must never block the
// direct connection it could otherwise make.
func systemProxyURL() *url.URL {
	key, err := registry.OpenKey(registry.CURRENT_USER, proxyRegistryPath, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer key.Close()

	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil {
		return nil
	}
	server, _, _ := key.GetStringValue("ProxyServer")
	pacURL, _, _ := key.GetStringValue("AutoConfigURL")
	return proxyFromSystemSettings(enabled == 1, server, pacURL)
}
