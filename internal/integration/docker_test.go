package integration

import (
	"errors"
	"fmt"
	"testing"
)

func TestNormalizeDockerDaemonUnavailable(t *testing.T) {
	raw := fmt.Errorf(`command failed: exit status 1
error during connect: this error may indicate that the docker daemon is not running: Get "http://%%2F%%2F.%%2Fpipe%%2Fdocker_engine/v1.45/containers/json?all=1&size=1": open //./pipe/docker_engine: The system cannot find the file specified.`)
	if err := normalizeDockerError(raw); !errors.Is(err, ErrDockerDaemonUnavailable) {
		t.Fatalf("normalizeDockerError() = %v, want ErrDockerDaemonUnavailable", err)
	}
}

func TestNormalizeDockerCLIUnavailable(t *testing.T) {
	raw := errors.New(`exec: "docker": executable file not found in %PATH%`)
	if err := normalizeDockerError(raw); !errors.Is(err, ErrDockerCLIUnavailable) {
		t.Fatalf("normalizeDockerError() = %v, want ErrDockerCLIUnavailable", err)
	}
}

func TestNormalizeDockerErrorKeepsUnknownErrors(t *testing.T) {
	raw := errors.New("unexpected docker error")
	if err := normalizeDockerError(raw); !errors.Is(err, raw) {
		t.Fatalf("normalizeDockerError() = %v, want original error", err)
	}
}
