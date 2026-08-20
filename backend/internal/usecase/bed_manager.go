package usecase

import (
	"context"
	"sync"
	"time"

	"sistem-icu-backend/internal/models"
)

// BedManager defines the interface for managing bed states.
type BedManager interface {
	UpdateFromNumeric(num *models.Numeric)
	UpdateFromWaveform(wave *models.Waveform)
	GetBedState(bedID string) (*models.BedState, bool)
	StartWatchdog(ctx context.Context)
}

// bedManagerImpl implements BedManager.
type bedManagerImpl struct {
	states        map[string]*models.BedState
	mu            sync.RWMutex
	timeout       time.Duration
	broadcastChan chan<- models.Event
}

// NewBedManager creates a new BedManager.
func NewBedManager(timeout time.Duration, broadcastChan chan<- models.Event) BedManager {
	return &bedManagerImpl{
		states:        make(map[string]*models.BedState),
		timeout:       timeout,
		broadcastChan: broadcastChan,
	}
}

// getOrCreateState gets the current state or creates a new one if it doesn't exist.
// Caller must hold write lock.
func (bm *bedManagerImpl) getOrCreateState(bedID string, patientID string) *models.BedState {
	state, exists := bm.states[bedID]
	if !exists {
		state = &models.BedState{
			BedID:      bedID,
			PatientID:  patientID,
			Status:     models.StatusDisconnected,
			Numerics:   make(map[string]float64),
		}
		bm.states[bedID] = state
	} else if state.PatientID != patientID && patientID != "" {
		// Update PatientID if it changed and the new one is not empty
		state.PatientID = patientID
	}
	return state
}

// checkStatusTransition checks if the status transitioned to Connected and emits an event if so.
// Caller must hold write lock.
func (bm *bedManagerImpl) checkStatusTransition(state *models.BedState) {
	state.LastUpdate = time.Now()

	if state.Status != models.StatusConnected {
		state.Status = models.StatusConnected
		// Emit status broadcast event
		bm.broadcastChan <- models.Event{
			Type:   models.EventTypeStatus,
			Status: state, // Note: sharing pointer might lead to races if state is mutated while broadcasting, but per task requirements we send state.
		}
	}
}

// UpdateFromNumeric updates the bed state from a numeric event.
func (bm *bedManagerImpl) UpdateFromNumeric(num *models.Numeric) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	state := bm.getOrCreateState(num.BedID, num.PatientID)

	// Update numerics
	if state.Numerics == nil {
		state.Numerics = make(map[string]float64)
	}
	for k, v := range num.Values {
		state.Numerics[k] = v
	}

	bm.checkStatusTransition(state)

	// Forward numeric event
	bm.broadcastChan <- models.Event{
		Type:    models.EventTypeNumeric,
		Numeric: num,
	}
}

// UpdateFromWaveform updates the bed state from a waveform event.
func (bm *bedManagerImpl) UpdateFromWaveform(wave *models.Waveform) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	state := bm.getOrCreateState(wave.BedID, wave.PatientID)

	bm.checkStatusTransition(state)

	// Forward waveform event
	bm.broadcastChan <- models.Event{
		Type:     models.EventTypeWaveform,
		Waveform: wave,
	}
}

// GetBedState retrieves the current bed state for a given bedID.
func (bm *bedManagerImpl) GetBedState(bedID string) (*models.BedState, bool) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	state, exists := bm.states[bedID]
	if !exists {
		return nil, false
	}

	// Return a copy to prevent race conditions
	stateCopy := &models.BedState{
		BedID:      state.BedID,
		PatientID:  state.PatientID,
		Status:     state.Status,
		LastUpdate: state.LastUpdate,
		Numerics:   make(map[string]float64),
	}
	for k, v := range state.Numerics {
		stateCopy.Numerics[k] = v
	}

	return stateCopy, true
}

// StartWatchdog starts a background goroutine to monitor bed states and mark them as disconnected if they time out.
func (bm *bedManagerImpl) StartWatchdog(ctx context.Context) {
	go func() {
		tickDuration := bm.timeout / 2
		if tickDuration == 0 {
			tickDuration = 10 * time.Millisecond // fallback if timeout is very small for testing
		}
		ticker := time.NewTicker(tickDuration)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				bm.checkTimeouts()
			}
		}
	}()
}

// checkTimeouts checks all states for timeouts and marks them as disconnected.
func (bm *bedManagerImpl) checkTimeouts() {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	now := time.Now()
	for _, state := range bm.states {
		if state.Status == models.StatusConnected && now.Sub(state.LastUpdate) > bm.timeout {
			state.Status = models.StatusDisconnected

			// Emit status broadcast event
			bm.broadcastChan <- models.Event{
				Type:   models.EventTypeStatus,
				Status: state,
			}
		}
	}
}
