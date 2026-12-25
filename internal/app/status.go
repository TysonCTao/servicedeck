package app

import (
	"sync"

	"servicedeck/internal/domain"
)

// statusRefreshWorkers limits how many status probes run concurrently when the
// frontend refreshes every managed service at once.
const statusRefreshWorkers = 4

func (a *App) RefreshManagedServiceStatus(id string) (domain.ManagedService, error) {
	return a.refreshManagedServiceStatus(id, true)
}

func (a *App) RefreshManagedServiceStatusSilent(id string) (domain.ManagedService, error) {
	return a.refreshManagedServiceStatus(id, false)
}

func (a *App) refreshManagedServiceStatus(id string, writeLog bool) (domain.ManagedService, error) {
	a.mu.RLock()
	item, err := a.requireLocked(id)
	a.mu.RUnlock()
	if err != nil {
		return domain.ManagedService{}, err
	}

	// Status detection runs external commands, so it must happen outside the
	// state lock. The lock is only held for the final state update.
	status, detectErr := a.runner.DetectStatus(item, writeLog)
	var ollamaModels []string
	if domain.NormalizeType(item.Type) == domain.TypeOllama {
		ollamaModels = a.ollamaModels(item.Path)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	current, err := a.requireLocked(id)
	if err != nil {
		return domain.ManagedService{}, err
	}
	check := &domain.StatusCheck{
		CheckedAt: a.nowTimestamp(),
		Result:    domain.CheckResultSuccess,
	}
	if detectErr != nil {
		check.Result = domain.CheckResultError
		check.Error = detectErr.Error()
	} else {
		current.Status = status
	}
	current.StatusCheck = check
	if len(ollamaModels) > 0 && domain.IsOllamaNotes(current) {
		domain.SetOllamaModelsNotes(&current, ollamaModels)
	}
	current.LastUpdated = a.nowLabel()
	a.managedServices[current.ID] = current
	if saveErr := a.saveLocked(); saveErr != nil {
		return domain.ManagedService{}, saveErr
	}
	if detectErr != nil {
		return current, detectErr
	}
	return current, nil
}

// RefreshAllManagedServicesStatuses probes every managed service with a small
// worker pool and persists the result once. It replaces the previous flow where
// the frontend called each service one by one and each call wrote the state
// file, which caused N command rounds and N disk writes per poll interval.
func (a *App) RefreshAllManagedServicesStatuses() error {
	a.mu.RLock()
	items := make([]domain.ManagedService, 0, len(a.order))
	for _, id := range a.order {
		if item, ok := a.managedServices[id]; ok {
			items = append(items, item)
		}
	}
	a.mu.RUnlock()
	if len(items) == 0 {
		return nil
	}

	type probeResult struct {
		id     string
		status string
		models []string
		err    error
	}

	results := make(chan probeResult, len(items))
	semaphore := make(chan struct{}, statusRefreshWorkers)
	var wg sync.WaitGroup

	for _, item := range items {
		wg.Add(1)
		go func(item domain.ManagedService) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			status, err := a.runner.DetectStatus(item, false)
			var ollamaModels []string
			if domain.NormalizeType(item.Type) == domain.TypeOllama {
				ollamaModels = a.ollamaModels(item.Path)
			}
			results <- probeResult{id: item.ID, status: status, models: ollamaModels, err: err}
		}(item)
	}
	wg.Wait()
	close(results)

	var firstErr error
	a.mu.Lock()
	for result := range results {
		current, ok := a.managedServices[result.id]
		if !ok {
			continue
		}
		check := &domain.StatusCheck{
			CheckedAt: a.nowTimestamp(),
			Result:    domain.CheckResultSuccess,
		}
		if result.err != nil {
			check.Result = domain.CheckResultError
			check.Error = result.err.Error()
			if firstErr == nil {
				firstErr = result.err
			}
		} else {
			current.Status = result.status
		}
		current.StatusCheck = check
		if len(result.models) > 0 && domain.IsOllamaNotes(current) {
			domain.SetOllamaModelsNotes(&current, result.models)
		}
		current.LastUpdated = a.nowLabel()
		a.managedServices[current.ID] = current
	}
	saveErr := a.saveLocked()
	a.mu.Unlock()

	if saveErr != nil {
		return saveErr
	}
	go a.refreshScannedWindowsServicePorts(false)
	return firstErr
}
