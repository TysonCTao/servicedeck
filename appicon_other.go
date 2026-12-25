//go:build !windows

package main

import _ "embed"

// appIcon is the PNG source used by macOS and Linux for the dock, window and
// tray icons. The platform build tasks derive .icns and the icon set from it.
//
//go:embed build/appicon.png
var appIcon []byte
