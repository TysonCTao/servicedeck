package app

import (
	"fmt"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/integration"
)

func (a *App) appendLog(entry domain.ExecutionLog) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.logs = append(a.logs, entry)
	const maxLogs = 300
	if len(a.logs) > maxLogs {
		a.logs = append([]domain.ExecutionLog(nil), a.logs[len(a.logs)-maxLogs:]...)
	}
}

func (a *App) GetManagedServiceLog(id string) (domain.ManagedServiceLogSnapshot, error) {
	a.mu.RLock()
	item, err := a.requireLocked(id)
	a.mu.RUnlock()
	if err != nil {
		return domain.ManagedServiceLogSnapshot{}, err
	}

	if item.Source == domain.SourceDockerContainer {
		content, err := a.runner.RunRaw(fmt.Sprintf("docker logs --tail 200 %s", item.SourceRef), "", 15*time.Second)
		if err != nil {
			return domain.ManagedServiceLogSnapshot{}, fmt.Errorf("%s log read failed: %w", item.Name, err)
		}
		return domain.ManagedServiceLogSnapshot{
			ServiceID: item.ID,
			Name:      item.Name,
			LogPath:   fmt.Sprintf("%s %s", domain.DockerContainerLogPathLabel, item.SourceRef),
			Content:   content,
			UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
		}, nil
	}

	logPath, err := integration.ResolveLogPath(item)
	if err != nil {
		return domain.ManagedServiceLogSnapshot{}, err
	}

	content, updatedAt, err := integration.ReadTail(logPath, integration.MaxLogTailBytes)
	if err != nil {
		return domain.ManagedServiceLogSnapshot{}, fmt.Errorf("%s log read failed: %w", item.Name, err)
	}

	return domain.ManagedServiceLogSnapshot{
		ServiceID: item.ID,
		Name:      item.Name,
		LogPath:   logPath,
		Content:   content,
		UpdatedAt: updatedAt,
	}, nil
}
