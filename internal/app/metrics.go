package app

import (
	"os"
	"runtime"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
	"servicedeck/internal/platform"
)

const resourceMetricsCacheTTL = 4 * time.Second

type resourceMetricTarget struct {
	ID          string
	Status      string
	Source      string
	SourceRef   string
	Path        string
	IsService   bool
	ServiceName string
}

// GetServiceResourceMetrics returns a cached resource snapshot for the managed
// services. CPU is reported as a share of total machine capacity: a fully used
// core on a 16-core machine reports 6.25%.
func (a *App) GetServiceResourceMetrics() []domain.ServiceResourceMetrics {
	a.resourceMetricsMu.Lock()
	defer a.resourceMetricsMu.Unlock()

	targets := a.resourceMetricTargets()
	signature := resourceMetricSignature(targets)
	now := time.Now()
	if !a.resourceMetricsSampled.IsZero() &&
		now.Sub(a.resourceMetricsSampled) < resourceMetricsCacheTTL &&
		signature == a.resourceMetricsSignature {
		return cloneResourceMetrics(a.resourceMetricsCache)
	}

	metrics := a.collectResourceMetrics(targets)
	a.resourceMetricsCache = metrics
	a.resourceMetricsSampled = time.Now()
	a.resourceMetricsSignature = signature
	return cloneResourceMetrics(metrics)
}

func (a *App) resourceMetricTargets() []resourceMetricTarget {
	a.mu.RLock()
	defer a.mu.RUnlock()

	targets := make([]resourceMetricTarget, 0, len(a.order))
	for _, id := range a.order {
		item, ok := a.managedServices[id]
		if !ok {
			continue
		}
		targets = append(targets, resourceMetricTarget{
			ID:          item.ID,
			Status:      item.Status,
			Source:      item.Source,
			SourceRef:   item.SourceRef,
			Path:        item.Path,
			IsService:   item.IsService,
			ServiceName: item.ServiceName,
		})
	}
	return targets
}

func resourceMetricSignature(targets []resourceMetricTarget) string {
	var builder strings.Builder
	for _, target := range targets {
		builder.WriteString(target.ID)
		builder.WriteByte('|')
		builder.WriteString(target.Status)
		builder.WriteByte('|')
		builder.WriteString(target.Source)
		builder.WriteByte('|')
		builder.WriteString(target.SourceRef)
		builder.WriteByte('|')
		builder.WriteString(target.Path)
		builder.WriteByte('|')
		builder.WriteString(target.ServiceName)
		builder.WriteByte('|')
		if target.IsService {
			builder.WriteString("service")
		} else {
			builder.WriteString("process")
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func cloneResourceMetrics(input []domain.ServiceResourceMetrics) []domain.ServiceResourceMetrics {
	if len(input) == 0 {
		return nil
	}
	return append([]domain.ServiceResourceMetrics(nil), input...)
}

func (a *App) collectResourceMetrics(targets []resourceMetricTarget) []domain.ServiceResourceMetrics {
	sampledAt := resourceSampleTime(time.Now())
	result := make([]domain.ServiceResourceMetrics, len(targets))
	index := make(map[string]int, len(targets))
	for position, target := range targets {
		result[position] = domain.ServiceResourceMetrics{
			ServiceID: target.ID,
			SampledAt: sampledAt,
		}
		index[target.ID] = position
	}

	dockerTargets := make([]resourceMetricTarget, 0)
	processTargets := make([]resourceMetricTarget, 0)
	lang := a.currentLang()
	for _, target := range targets {
		if !resourceMetricActiveStatus(target.Status) {
			continue
		}
		if target.Source == domain.SourceDockerContainer && strings.TrimSpace(target.SourceRef) != "" {
			dockerTargets = append(dockerTargets, target)
			continue
		}
		processTargets = append(processTargets, target)
	}

	if len(dockerTargets) > 0 {
		refs := make([]string, 0, len(dockerTargets))
		for _, target := range dockerTargets {
			refs = append(refs, target.SourceRef)
		}
		samples, err := integration.CollectDockerResourceSamples(a.runner, refs)
		if err != nil {
			for _, target := range dockerTargets {
				result[index[target.ID]].Error = err.Error()
			}
		} else {
			for _, target := range dockerTargets {
				entry := &result[index[target.ID]]
				sample, ok := samples[strings.TrimSpace(target.SourceRef)]
				if !ok {
					entry.Error = i18n.T(lang, i18n.KeyMetricsDockerContainerMissing)
					continue
				}
				applyDockerResourceMetrics(entry, sample, runtime.NumCPU(), lang)
			}
		}
	}

	if len(processTargets) > 0 {
		snapshot, err := integration.CollectProcessSnapshot(a.runner)
		if err != nil {
			for _, target := range processTargets {
				result[index[target.ID]].Error = err.Error()
			}
		} else {
			applyProcessResourceMetrics(result, index, processTargets, snapshot, lang)
		}
	}

	return result
}

func resourceMetricActiveStatus(status string) bool {
	return status == "running" || status == "starting"
}

func applyDockerResourceMetrics(entry *domain.ServiceResourceMetrics, sample integration.DockerResourceSample, logicalProcessors int, lang i18n.Lang) {
	if !sample.Running {
		return
	}
	if !sample.HasStats {
		entry.Error = i18n.T(lang, i18n.KeyMetricsDockerStatsUnavailable)
		return
	}
	if logicalProcessors <= 0 {
		logicalProcessors = runtime.NumCPU()
	}

	now := time.Now()
	entry.Running = true
	entry.SampledAt = resourceSampleTime(now)
	entry.CPUPercent = clampPercent(sample.CPUPerc / float64(logicalProcessors))
	entry.MemoryPercent = clampPercent(sample.MemPerc)
	if !sample.StartedAt.IsZero() {
		entry.StartedAt = resourceSampleTime(sample.StartedAt)
		if seconds := now.Sub(sample.StartedAt).Seconds(); seconds > 0 {
			entry.UptimeSeconds = int64(seconds)
		}
	}
}

func applyProcessResourceMetrics(
	result []domain.ServiceResourceMetrics,
	index map[string]int,
	targets []resourceMetricTarget,
	snapshot integration.ProcessSnapshot,
	lang i18n.Lang,
) {
	firstByPID := make(map[int]integration.ProcessSample, len(snapshot.Processes))
	children := make(map[int][]int)
	for _, process := range snapshot.Processes {
		firstByPID[process.PID] = process
		if process.ParentPID > 0 {
			children[process.ParentPID] = append(children[process.ParentPID], process.PID)
		}
	}
	secondByPID := make(map[int]integration.ProcessCPUSample, len(snapshot.Samples))
	for _, sample := range snapshot.Samples {
		secondByPID[sample.PID] = sample
	}
	servicePIDs := make(map[string]int, len(snapshot.Services))
	for _, service := range snapshot.Services {
		servicePIDs[strings.ToLower(strings.TrimSpace(service.Name))] = service.ProcessID
	}

	logicalProcessors := snapshot.LogicalProcessors
	if logicalProcessors <= 0 {
		logicalProcessors = runtime.NumCPU()
	}
	tickSeconds := snapshot.CPUTickSeconds
	if tickSeconds <= 0 {
		// Snapshots built before the unit was reported carried Windows 100ns
		// ticks, which is what earlier builds always assumed.
		tickSeconds = 1e-7
	}
	now := time.Now()

	for _, target := range targets {
		entry := &result[index[target.ID]]

		var rootPIDs []int
		if target.IsService {
			pid := servicePIDs[strings.ToLower(strings.TrimSpace(target.ServiceName))]
			if pid <= 0 {
				entry.Error = i18n.T(lang, i18n.KeyMetricsServiceProcessMissing)
				continue
			}
			rootPIDs = []int{pid}
		} else {
			servicePath := strings.TrimSpace(target.Path)
			if servicePath == "" {
				entry.Error = i18n.T(lang, i18n.KeyMetricsInstallPathMissing)
				continue
			}
			for _, process := range snapshot.Processes {
				if processPathMatches(process.Path, servicePath) {
					rootPIDs = append(rootPIDs, process.PID)
				}
			}
			if len(rootPIDs) == 0 {
				entry.Error = i18n.T(lang, i18n.KeyMetricsProcessPathMismatch)
				continue
			}
		}

		targetPIDs := collectProcessTree(rootPIDs, children)
		running := false
		var cpuTicks uint64
		var memoryBytes uint64
		earliestStart := time.Time{}

		for _, pid := range targetPIDs {
			first, hasFirst := firstByPID[pid]
			second, hasSecond := secondByPID[pid]
			if hasFirst && !first.CreatedAt.IsZero() && (earliestStart.IsZero() || first.CreatedAt.Before(earliestStart)) {
				earliestStart = first.CreatedAt
			}
			if !hasSecond {
				continue
			}
			running = true
			memoryBytes += second.WorkingSetBytes
			if hasFirst && second.CPUTicks >= first.CPUTicks {
				cpuTicks += second.CPUTicks - first.CPUTicks
			}
		}

		if !running {
			entry.Error = i18n.T(lang, i18n.KeyMetricsProcessNotRunning)
			continue
		}

		entry.Running = true
		entry.SampledAt = resourceSampleTime(now)
		if !earliestStart.IsZero() {
			entry.StartedAt = resourceSampleTime(earliestStart)
			if uptime := now.Sub(earliestStart).Seconds(); uptime > 0 {
				entry.UptimeSeconds = int64(uptime)
			}
		}
		if snapshot.ElapsedSeconds > 0 && logicalProcessors > 0 {
			cpuSeconds := float64(cpuTicks) * tickSeconds
			entry.CPUPercent = clampPercent(cpuSeconds / snapshot.ElapsedSeconds / float64(logicalProcessors) * 100)
		}
		if snapshot.TotalMemoryBytes > 0 {
			entry.MemoryPercent = clampPercent(float64(memoryBytes) / float64(snapshot.TotalMemoryBytes) * 100)
		}
	}
}

func collectProcessTree(roots []int, children map[int][]int) []int {
	queue := append([]int(nil), roots...)
	seen := make(map[int]struct{}, len(roots))
	result := make([]int, 0, len(roots))
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if _, ok := seen[pid]; ok {
			continue
		}
		seen[pid] = struct{}{}
		result = append(result, pid)
		queue = append(queue, children[pid]...)
	}
	return result
}

func processPathMatches(processPath, servicePath string) bool {
	processKey := platform.PathKey(processPath)
	serviceKey := platform.PathKey(servicePath)
	if processKey == "" || serviceKey == "" {
		return false
	}
	if processKey == serviceKey {
		return true
	}
	// A configured directory matches every process started from inside it. An
	// executable path has to match exactly, because a sibling executable is a
	// different program.
	if strings.HasSuffix(serviceKey, ".exe") {
		return false
	}
	return strings.HasPrefix(processKey, serviceKey+string(os.PathSeparator))
}

func clampPercent(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func resourceSampleTime(now time.Time) string {
	return now.UTC().Format("2006-01-02T15:04:05.000Z")
}
