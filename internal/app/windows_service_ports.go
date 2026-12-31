package app

import (
	"slices"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/integration"
)

const windowsServicePortsRefreshInterval = 20 * time.Second

func isScannedWindowsServiceForPorts(item domain.ManagedService) bool {
	if !item.IsService || strings.TrimSpace(item.ServiceName) == "" {
		return false
	}
	// Ports are refreshed for services imported from a native service scan;
	// manually added services keep the ports the user entered.
	switch item.Source {
	case domain.SourceWindowsService, domain.SourceLaunchdService, domain.SourceSystemdService:
		return true
	default:
		return false
	}
}

// refreshScannedWindowsServicePorts refreshes ports only for services imported
// from the Windows service scan. Manually added services keep the ports entered
// by the user, even when they are also registered as Windows services.
func (a *App) refreshScannedWindowsServicePorts(force bool) {
	a.windowsPortsMu.Lock()
	if a.windowsPortsRefreshing ||
		(!force && !a.windowsPortsRefreshedAt.IsZero() && time.Since(a.windowsPortsRefreshedAt) < windowsServicePortsRefreshInterval) {
		a.windowsPortsMu.Unlock()
		return
	}
	a.windowsPortsRefreshing = true
	a.windowsPortsMu.Unlock()

	defer func() {
		a.windowsPortsMu.Lock()
		a.windowsPortsRefreshing = false
		a.windowsPortsRefreshedAt = time.Now()
		a.windowsPortsMu.Unlock()
	}()

	a.mu.RLock()
	hasScannedService := false
	for _, item := range a.managedServices {
		if isScannedWindowsServiceForPorts(item) {
			hasScannedService = true
			break
		}
	}
	a.mu.RUnlock()
	if !hasScannedService {
		return
	}

	portsByService, err := integration.ListWindowsServiceListeningPorts(a.runner)
	if err != nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	changed := false
	for id, item := range a.managedServices {
		if !isScannedWindowsServiceForPorts(item) {
			continue
		}
		next := append([]string(nil), portsByService[strings.ToLower(strings.TrimSpace(item.ServiceName))]...)
		if slices.Equal(item.Ports, next) {
			continue
		}
		item.Ports = next
		a.managedServices[id] = item
		changed = true
	}
	if changed {
		_ = a.saveLocked()
	}
}
