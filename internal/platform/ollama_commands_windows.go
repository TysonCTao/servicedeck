//go:build windows

package platform

// OllamaStatusCommand is the PowerShell-free probe the Windows build has always
// used: curl.exe ships with Windows and writes to nul.
func OllamaStatusCommand() string {
	return `curl.exe -fsS http://127.0.0.1:11434/api/tags >nul 2>&1`
}

// OllamaStopCommand kills the desktop app and the server process.
func OllamaStopCommand() string {
	return "taskkill /F /IM \"ollama app.exe\" >nul 2>&1\r\ntaskkill /F /IM ollama.exe >nul 2>&1\r\nexit /b 0"
}
