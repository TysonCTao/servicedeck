package integration

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"servicedeck/internal/command"
)

// DockerResourceSample is the resource snapshot for one Docker container.
type DockerResourceSample struct {
	Running   bool
	HasStats  bool
	StartedAt time.Time
	CPUPerc   float64
	MemPerc   float64
}

type dockerStatsRecord struct {
	Name    string `json:"Name"`
	CPUPerc string `json:"CPUPerc"`
	MemPerc string `json:"MemPerc"`
}

// CollectDockerResourceSamples reads CPU/memory stats and start times for the
// given container names. CPU is returned using Docker's single-core percentage
// convention; callers normalize it to whole-machine CPU.
func CollectDockerResourceSamples(r *command.Runner, refs []string) (map[string]DockerResourceSample, error) {
	refs = uniqueTrimmedStrings(refs)
	if len(refs) == 0 {
		return map[string]DockerResourceSample{}, nil
	}

	statsOutput, err := r.RunRaw(`docker stats --no-stream --format "{{json .}}"`, "", 15*time.Second)
	if err != nil {
		return nil, err
	}

	samples := make(map[string]DockerResourceSample)
	statsLines := strings.Split(strings.TrimSpace(statsOutput), "\n")
	for _, line := range statsLines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var record dockerStatsRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			continue
		}
		name := strings.TrimSpace(record.Name)
		if name == "" {
			continue
		}
		sample := samples[name]
		sample.HasStats = true
		sample.CPUPerc = parseDockerPercent(record.CPUPerc)
		sample.MemPerc = parseDockerPercent(record.MemPerc)
		samples[name] = sample
	}

	quotedRefs := make([]string, 0, len(refs))
	for _, ref := range refs {
		quotedRefs = append(quotedRefs, `"`+ref+`"`)
	}
	inspectCommand := `docker inspect --format "{{.Name}}|{{.State.Running}}|{{.State.StartedAt}}" ` + strings.Join(quotedRefs, " ")
	inspectOutput, err := r.RunRaw(inspectCommand, "", 15*time.Second)
	if err != nil {
		return nil, err
	}

	for _, line := range strings.Split(strings.TrimSpace(inspectOutput), "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) < 3 {
			continue
		}
		name := strings.TrimPrefix(parts[0], "/")
		if name == "" {
			continue
		}
		sample := samples[name]
		sample.Running = strings.EqualFold(strings.TrimSpace(parts[1]), "true")
		if startedAt, parseErr := time.Parse(time.RFC3339Nano, strings.TrimSpace(parts[2])); parseErr == nil {
			sample.StartedAt = startedAt
		}
		samples[name] = sample
	}
	return samples, nil
}

func parseDockerPercent(value string) float64 {
	value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "%"))
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || parsed < 0 {
		return 0
	}
	return parsed
}

func uniqueTrimmedStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
