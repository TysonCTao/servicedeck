//go:build windows

package integration

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

func encodePowerShellScript(script string) string {
	encoded := utf16.Encode([]rune(script))
	raw := make([]byte, 0, len(encoded)*2)
	for _, value := range encoded {
		raw = append(raw, byte(value), byte(value>>8))
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func virtualMachinePowerShell(script string) string {
	const utf8Prefix = "[Console]::OutputEncoding=[System.Text.Encoding]::UTF8;$OutputEncoding=[System.Text.Encoding]::UTF8;\n"
	return "powershell -NoProfile -ExecutionPolicy Bypass -EncodedCommand " + encodePowerShellScript(utf8Prefix+script)
}

func runVirtualMachinePowerShell(r *command.Runner, script string, timeout time.Duration) (string, error) {
	return r.RunRaw(virtualMachinePowerShell(script), "", timeout)
}

func escapePowerShellSingleQuote(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

func quoteWindowsArgument(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
}

func guessGuestOSFromText(value string) string {
	lower := strings.ToLower(value)
	switch {
	case strings.Contains(lower, "windows"):
		return domain.VMGuestWindows
	case strings.Contains(lower, "linux"), strings.Contains(lower, "ubuntu"),
		strings.Contains(lower, "debian"), strings.Contains(lower, "fedora"),
		strings.Contains(lower, "centos"), strings.Contains(lower, "red hat"),
		strings.Contains(lower, "redhat"), strings.Contains(lower, "suse"),
		strings.Contains(lower, "rocky"), strings.Contains(lower, "alma"),
		strings.Contains(lower, "kali"), strings.Contains(lower, "arch"),
		strings.Contains(lower, "gentoo"):
		return domain.VMGuestLinux
	default:
		return domain.VMGuestUnknown
	}
}

// ScanVirtualMachines discovers VMs from every locally available provider.
// Providers whose CLI/module is not installed are silently skipped so one
// missing hypervisor does not hide the others.
func ScanVirtualMachines(r *command.Runner) ([]domain.VirtualMachineScanCandidate, error) {
	candidates := make([]domain.VirtualMachineScanCandidate, 0, 16)
	candidates = append(candidates, scanHyperVVirtualMachines(r)...)
	candidates = append(candidates, scanVirtualBoxVirtualMachines(r)...)
	candidates = append(candidates, scanVMwareVirtualMachines(r)...)
	candidates = append(candidates, scanWSLDistros()...)

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Provider != candidates[j].Provider {
			return candidates[i].Provider < candidates[j].Provider
		}
		return strings.ToLower(candidates[i].Name) < strings.ToLower(candidates[j].Name)
	})
	return candidates, nil
}

type hyperVVMRecord struct {
	Name  string `json:"Name"`
	State string `json:"State"`
	Notes string `json:"Notes"`
}

func scanHyperVVirtualMachines(r *command.Runner) []domain.VirtualMachineScanCandidate {
	script := `$ErrorActionPreference='Stop'
try {
  $vms = @(Get-VM | Select-Object Name,@{n='State';e={$_.State.ToString()}},Notes)
  if ($vms.Count -eq 0) { '[]' } else { ConvertTo-Json -InputObject $vms -Depth 2 -Compress }
} catch { '[]' }`
	output, err := runVirtualMachinePowerShell(r, script, 20*time.Second)
	if err != nil || strings.TrimSpace(output) == "" {
		return nil
	}
	records := make([]hyperVVMRecord, 0, 8)
	trimmed := strings.TrimSpace(output)
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &records); err != nil {
			return nil
		}
	} else if trimmed != "null" {
		var single hyperVVMRecord
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			return nil
		}
		records = append(records, single)
	}

	candidates := make([]domain.VirtualMachineScanCandidate, 0, len(records))
	for _, record := range records {
		name := strings.TrimSpace(record.Name)
		if name == "" {
			continue
		}
		detail := strings.TrimSpace(record.State)
		candidates = append(candidates, domain.VirtualMachineScanCandidate{
			Provider:     domain.VMProviderHyperV,
			ProviderRef:  name,
			Name:         name,
			GuestOS:      domain.VMGuestUnknown,
			Status:       domain.NormalizeVMStatus(detail),
			StatusDetail: detail,
		})
	}
	return candidates
}

func parseVirtualBoxVMs(output string) []domain.VirtualMachineScanCandidate {
	candidates := make([]domain.VirtualMachineScanCandidate, 0, 8)
	current := make(map[string]string)
	flush := func() {
		name := strings.TrimSpace(current["Name"])
		if name == "" {
			current = make(map[string]string)
			return
		}
		detail := strings.TrimSpace(current["State"])
		ref := strings.TrimSpace(current["UUID"])
		if ref == "" {
			ref = name
		}
		candidates = append(candidates, domain.VirtualMachineScanCandidate{
			Provider:     domain.VMProviderVirtualBox,
			ProviderRef:  ref,
			Name:         name,
			GuestOS:      guessGuestOSFromText(current["Guest OS"]),
			Status:       domain.NormalizeVMStatus(detail),
			StatusDetail: detail,
		})
		current = make(map[string]string)
	}

	scanner := bufio.NewScanner(strings.NewReader(output))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			flush()
			continue
		}
		index := strings.Index(line, ":")
		if index <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:index])
		value := strings.TrimSpace(line[index+1:])
		if key == "Name" && strings.TrimSpace(current["Name"]) != "" {
			flush()
		}
		current[key] = value
	}
	flush()
	return candidates
}

func scanVirtualBoxVirtualMachines(r *command.Runner) []domain.VirtualMachineScanCandidate {
	output, err := r.RunRaw("VBoxManage list vms --long", "", 20*time.Second)
	if err != nil || strings.TrimSpace(output) == "" {
		return nil
	}
	return parseVirtualBoxVMs(output)
}

func listVMwareRunningPaths(r *command.Runner) []string {
	output, err := r.RunRaw("vmrun -T ws list", "", 15*time.Second)
	if err != nil {
		return nil
	}
	paths := make([]string, 0, 4)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		value := strings.TrimSpace(line)
		if value == "" || !strings.HasSuffix(strings.ToLower(value), ".vmx") {
			continue
		}
		paths = append(paths, filepath.Clean(value))
	}
	return paths
}

func scanVMwareVirtualMachines(r *command.Runner) []domain.VirtualMachineScanCandidate {
	runningPaths := listVMwareRunningPaths(r)
	running := make(map[string]struct{}, len(runningPaths))
	for _, path := range runningPaths {
		running[strings.ToLower(filepath.Clean(path))] = struct{}{}
	}

	// vmrun can only list powered-on VMs. Search the default Workstation
	// library directories for powered-off definitions as well.
	script := `$ErrorActionPreference='SilentlyContinue'
$roots = @()
if ($env:USERPROFILE) {
  $roots += (Join-Path $env:USERPROFILE 'Documents\Virtual Machines')
  $roots += (Join-Path $env:USERPROFILE 'Virtual Machines')
}
$files = @(foreach ($root in $roots) {
  if (Test-Path -LiteralPath $root) {
    Get-ChildItem -LiteralPath $root -Filter *.vmx -Recurse -ErrorAction SilentlyContinue | Select-Object -First 200 -ExpandProperty FullName
  }
})
if ($files.Count -eq 0) { '[]' } else { ConvertTo-Json -InputObject $files -Compress }`
	found := make(map[string]struct{})
	output, err := runVirtualMachinePowerShell(r, script, 25*time.Second)
	if err == nil && strings.TrimSpace(output) != "" {
		trimmed := strings.TrimSpace(output)
		var paths []string
		if strings.HasPrefix(trimmed, "[") {
			_ = json.Unmarshal([]byte(trimmed), &paths)
		} else {
			var single string
			if json.Unmarshal([]byte(trimmed), &single) == nil {
				paths = append(paths, single)
			}
		}
		for _, path := range paths {
			path = strings.TrimSpace(path)
			if path == "" {
				continue
			}
			found[strings.ToLower(filepath.Clean(path))] = struct{}{}
		}
	}
	for _, path := range runningPaths {
		found[strings.ToLower(filepath.Clean(path))] = struct{}{}
	}

	candidates := make([]domain.VirtualMachineScanCandidate, 0, len(found))
	for key := range found {
		path := key
		detail := "Stopped"
		if _, ok := running[key]; ok {
			detail = "Running"
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		candidates = append(candidates, domain.VirtualMachineScanCandidate{
			Provider:     domain.VMProviderVMware,
			ProviderRef:  path,
			Name:         name,
			GuestOS:      domain.VMGuestUnknown,
			Status:       domain.NormalizeVMStatus(detail),
			StatusDetail: detail,
		})
	}
	return candidates
}

func decodeWSLOutput(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	hasNUL := false
	for _, value := range raw {
		if value == 0 {
			hasNUL = true
			break
		}
	}
	if !hasNUL {
		return strings.TrimPrefix(string(raw), "\ufeff")
	}
	if len(raw) >= 2 && raw[0] == 0xff && raw[1] == 0xfe {
		raw = raw[2:]
	}
	if len(raw)%2 != 0 {
		raw = raw[:len(raw)-1]
	}
	values := make([]uint16, 0, len(raw)/2)
	for index := 0; index+1 < len(raw); index += 2 {
		values = append(values, uint16(raw[index])|uint16(raw[index+1])<<8)
	}
	return strings.TrimPrefix(string(utf16.Decode(values)), "\ufeff")
}

func listWSLDistros() []struct {
	Name   string
	State  string
	Status string
} {
	cmd := exec.Command("wsl.exe", "--list", "--verbose")
	cmd.Env = append(os.Environ(), "WSL_UTF8=1")
	platform.ApplyHiddenCommandAttrs(cmd)
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	text := decodeWSLOutput(output)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	result := make([]struct {
		Name   string
		State  string
		Status string
	}, 0, 8)
	for _, line := range lines {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 3 {
			continue
		}
		if fields[0] == "*" {
			fields = fields[1:]
		} else if strings.HasPrefix(fields[0], "*") {
			fields[0] = strings.TrimPrefix(fields[0], "*")
		}
		if len(fields) < 3 {
			continue
		}
		if _, err := strconv.Atoi(fields[len(fields)-1]); err != nil {
			continue
		}
		state := fields[len(fields)-2]
		name := strings.Join(fields[:len(fields)-2], " ")
		if name == "" {
			continue
		}
		result = append(result, struct {
			Name   string
			State  string
			Status string
		}{Name: name, State: state, Status: domain.NormalizeVMStatus(state)})
	}
	return result
}

func scanWSLDistros() []domain.VirtualMachineScanCandidate {
	distros := listWSLDistros()
	candidates := make([]domain.VirtualMachineScanCandidate, 0, len(distros))
	for _, distro := range distros {
		candidates = append(candidates, domain.VirtualMachineScanCandidate{
			Provider:     domain.VMProviderWSL,
			ProviderRef:  distro.Name,
			Name:         distro.Name,
			GuestOS:      domain.VMGuestLinux,
			Status:       distro.Status,
			StatusDetail: distro.State,
		})
	}
	return candidates
}

// GetVirtualMachineState queries the provider for the current VM state.
func GetVirtualMachineState(r *command.Runner, provider, ref string) (string, string, error) {
	provider = domain.NormalizeVMProvider(provider)
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return domain.VMStatusUnknown, "", errors.New(i18n.Tf(i18n.KeyVMIdentifierEmpty))
	}

	switch provider {
	case domain.VMProviderHyperV:
		script := fmt.Sprintf(`(Get-VM -Name '%s' -ErrorAction Stop).State.ToString()`, escapePowerShellSingleQuote(ref))
		output, err := runVirtualMachinePowerShell(r, script, 15*time.Second)
		if err != nil {
			return domain.VMStatusUnknown, "", err
		}
		detail := strings.TrimSpace(output)
		if detail == "" {
			return domain.VMStatusUnknown, "", errors.New(i18n.Tf(i18n.KeyVMHyperVStatusUnavailable))
		}
		return domain.NormalizeVMStatus(detail), detail, nil

	case domain.VMProviderVirtualBox:
		output, err := r.RunRaw("VBoxManage showvminfo "+quoteWindowsArgument(ref)+" --machinereadable", "", 15*time.Second)
		if err != nil {
			return domain.VMStatusUnknown, "", err
		}
		detail := ""
		for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "VMState=") {
				detail = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "VMState=")), `"`)
				break
			}
		}
		if detail == "" {
			return domain.VMStatusUnknown, "", errors.New(i18n.Tf(i18n.KeyVMVirtualBoxStatusUnavailable))
		}
		return domain.NormalizeVMStatus(detail), detail, nil

	case domain.VMProviderVMware:
		paths := listVMwareRunningPaths(r)
		target := strings.ToLower(filepath.Clean(ref))
		detail := "Stopped"
		for _, path := range paths {
			if strings.ToLower(filepath.Clean(path)) == target {
				detail = "Running"
				break
			}
		}
		return domain.NormalizeVMStatus(detail), detail, nil

	case domain.VMProviderWSL:
		for _, distro := range listWSLDistros() {
			if strings.EqualFold(distro.Name, ref) {
				return distro.Status, distro.State, nil
			}
		}
		return domain.VMStatusStopped, "NotFound", nil
	default:
		return domain.VMStatusUnknown, "", errors.New(i18n.Tf(i18n.KeyVMStatusProbeUnsupported))
	}
}

func StartVirtualMachine(r *command.Runner, provider, ref string) error {
	provider = domain.NormalizeVMProvider(provider)
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return errors.New(i18n.Tf(i18n.KeyVMIdentifierEmpty))
	}
	switch provider {
	case domain.VMProviderHyperV:
		script := fmt.Sprintf("Start-VM -Name '%s' -ErrorAction Stop", escapePowerShellSingleQuote(ref))
		_, err := runVirtualMachinePowerShell(r, script, 60*time.Second)
		return err
	case domain.VMProviderVirtualBox:
		_, err := r.RunRaw("VBoxManage startvm "+quoteWindowsArgument(ref)+" --type headless", "", 90*time.Second)
		return err
	case domain.VMProviderVMware:
		_, err := r.RunRaw("vmrun -T ws start "+quoteWindowsArgument(ref)+" nogui", "", 120*time.Second)
		return err
	case domain.VMProviderWSL:
		_, err := r.RunRaw("wsl.exe -d "+quoteWindowsArgument(ref)+" -e true", "", 30*time.Second)
		return err
	default:
		return errors.New(i18n.Tf(i18n.KeyVMLocalStartUnsupported))
	}
}

func StopVirtualMachine(r *command.Runner, provider, ref string) error {
	provider = domain.NormalizeVMProvider(provider)
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return errors.New(i18n.Tf(i18n.KeyVMIdentifierEmpty))
	}
	switch provider {
	case domain.VMProviderHyperV:
		script := fmt.Sprintf("Stop-VM -Name '%s' -ErrorAction Stop", escapePowerShellSingleQuote(ref))
		_, err := runVirtualMachinePowerShell(r, script, 60*time.Second)
		return err
	case domain.VMProviderVirtualBox:
		_, err := r.RunRaw("VBoxManage controlvm "+quoteWindowsArgument(ref)+" acpipowerbutton", "", 60*time.Second)
		return err
	case domain.VMProviderVMware:
		_, err := r.RunRaw("vmrun -T ws stop "+quoteWindowsArgument(ref)+" soft", "", 120*time.Second)
		return err
	case domain.VMProviderWSL:
		_, err := r.RunRaw("wsl.exe --terminate "+quoteWindowsArgument(ref), "", 30*time.Second)
		return err
	default:
		return errors.New(i18n.Tf(i18n.KeyVMLocalStopUnsupported))
	}
}

// OpenVirtualMachineConsole opens the provider's native console window.
func OpenVirtualMachineConsole(provider, ref string) error {
	provider = domain.NormalizeVMProvider(provider)
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return errors.New(i18n.Tf(i18n.KeyVMIdentifierEmpty))
	}
	switch provider {
	case domain.VMProviderHyperV:
		if err := exec.Command("vmconnect.exe", "localhost", ref).Start(); err != nil {
			return fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMHyperVConsoleFailed), err)
		}
		return nil
	case domain.VMProviderVirtualBox:
		if err := exec.Command("VirtualBox", "--startvm", ref).Start(); err != nil {
			return fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMVirtualBoxConsoleFailed), err)
		}
		return nil
	case domain.VMProviderVMware:
		if err := exec.Command("explorer.exe", ref).Start(); err != nil {
			return fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMVMwareConsoleFailed), err)
		}
		return nil
	default:
		return errors.New(i18n.Tf(i18n.KeyVMConsoleUnsupported))
	}
}

func VirtualMachineProviderSupportsControl(provider string) bool {
	switch domain.NormalizeVMProvider(provider) {
	case domain.VMProviderHyperV, domain.VMProviderVirtualBox, domain.VMProviderVMware, domain.VMProviderWSL:
		return true
	default:
		return false
	}
}
