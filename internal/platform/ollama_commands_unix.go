//go:build !windows

package platform

// OllamaStatusCommand probes the local API. Every macOS install has curl, and
// the daemon may be running without the CLI.
func OllamaStatusCommand() string {
	return `curl -fsS http://127.0.0.1:11434/api/tags >/dev/null 2>&1`
}

// OllamaStopCommand stops both the menu bar app and the server process. The
// trailing true keeps a "nothing to kill" result from being reported as a
// failed stop.
func OllamaStopCommand() string {
	return `pkill -f "ollama serve" >/dev/null 2>&1; pkill -f "/Ollama.app/" >/dev/null 2>&1; true`
}
