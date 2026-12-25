package main

import _ "embed"

// appIcon is the multi-frame ICO used for the window, tray and taskbar icons.
// Windows picks the frame that matches the current DPI from this container.
//
//go:embed build/windows/icon.ico
var appIcon []byte
