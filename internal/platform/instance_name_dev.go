//go:build !production

package platform

// InstanceName is the product name used by development builds. It scopes the
// single-instance mutex and the window titles, so release and development
// builds can run side by side while each build still allows one instance.
func InstanceName() string {
	return "ServiceDeck Dev"
}
