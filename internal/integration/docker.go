package integration

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

// dockerSentinel is a package-level error whose message is rendered in the
// language that is current when it is printed. Its identity never changes, so
// errors.Is keeps matching it.
type dockerSentinel struct{ key i18n.Key }

func (e *dockerSentinel) Error() string { return i18n.Tf(e.key) }

var (
	ErrDockerDaemonUnavailable = &dockerSentinel{key: i18n.KeyDockerDaemonUnavailable}
	ErrDockerCLIUnavailable    = &dockerSentinel{key: i18n.KeyDockerCLIUnavailable}
)

func normalizeDockerError(err error) error {
	if err == nil {
		return nil
	}
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "error during connect"),
		strings.Contains(message, "is the docker daemon running"),
		strings.Contains(message, "docker_engine"),
		strings.Contains(message, "open //./pipe/docker_engine"):
		return ErrDockerDaemonUnavailable
	case strings.Contains(message, "executable file not found") && strings.Contains(message, "docker"),
		strings.Contains(message, "docker: not found"),
		strings.Contains(message, "不是内部或外部命令") && strings.Contains(message, "docker"):
		return ErrDockerCLIUnavailable
	default:
		return err
	}
}

var dockerPortPattern = regexp.MustCompile(`(?:(?:0\.0\.0\.0|::):)?(\d+)->(\d+)`)

type dockerPSRecord struct {
	ID     string `json:"ID"`
	Image  string `json:"Image"`
	Names  string `json:"Names"`
	State  string `json:"State"`
	Status string `json:"Status"`
	Ports  string `json:"Ports"`
}

func ListDockerContainers(r *command.Runner) ([]domain.DockerContainer, error) {
	output, err := r.RunRaw(`docker ps -a --format "{{json .}}"`, "", 10*time.Second)
	if err != nil {
		return nil, normalizeDockerError(err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	containers := make([]domain.DockerContainer, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var record dockerPSRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			continue
		}
		name := strings.TrimSpace(record.Names)
		container := domain.DockerContainer{
			ID:          strings.TrimSpace(record.ID),
			Name:        name,
			Image:       strings.TrimSpace(record.Image),
			State:       strings.TrimSpace(record.State),
			Status:      strings.TrimSpace(record.Status),
			Type:        GuessDockerContainerType(record.Image, name),
			Ports:       ParseDockerPorts(record.Ports),
			ProgramName: DockerContainerProgramName(name),
		}
		containers = append(containers, container)
	}
	return containers, nil
}

func FindDockerContainer(r *command.Runner, ref string) (domain.DockerContainer, error) {
	containers, err := ListDockerContainers(r)
	if err != nil {
		return domain.DockerContainer{}, err
	}
	for _, container := range containers {
		if strings.EqualFold(container.Name, ref) || strings.EqualFold(container.ID, ref) {
			return container, nil
		}
	}
	return domain.DockerContainer{}, fmt.Errorf("docker container %q not found", ref)
}

func DockerContainerProgramName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "来自Docker的容器"
	}
	return fmt.Sprintf("[来自Docker] %s", name)
}

func ParseDockerPorts(value string) []string {
	matches := dockerPortPattern.FindAllStringSubmatch(value, -1)
	if len(matches) == 0 {
		return nil
	}
	ports := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 && strings.TrimSpace(match[1]) != "" {
			ports = append(ports, strings.TrimSpace(match[1]))
			continue
		}
		if len(match) > 2 && strings.TrimSpace(match[2]) != "" {
			ports = append(ports, strings.TrimSpace(match[2]))
		}
	}
	return domain.CleanPorts(ports)
}

func GuessDockerContainerType(image string, name string) string {
	guessed := domain.DetectServiceType(image + " " + name)
	if guessed == "generic" || guessed == "docker" {
		return domain.TypeDockerApp
	}
	return guessed
}

func NormalizeDockerContainerState(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return "running"
	default:
		return "stopped"
	}
}
