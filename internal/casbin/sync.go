package casbin

import (
	"context"
	"sync"
	"time"

	"beans/admin/internal/logger"
)

type SyncConfig struct {
	Enabled       bool          // Enable auto sync
	Interval      time.Duration // Sync interval
	SyncOnStartup bool          // Sync immediately on startup
}

type Syncer struct {
	manager   *Manager
	config    SyncConfig
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	syncChan  chan struct{} // Manual trigger channel
	lastSync  time.Time
	syncMutex sync.RWMutex
	isRunning bool
	runMutex  sync.RWMutex
}

func NewSyncer(manager *Manager, config SyncConfig) *Syncer {
	ctx, cancel := context.WithCancel(context.Background())
	return &Syncer{
		manager:  manager,
		config:   config,
		ctx:      ctx,
		cancel:   cancel,
		syncChan: make(chan struct{}, 1),
	}
}

// Start starts the auto sync goroutine
func (s *Syncer) Start() {
	s.runMutex.Lock()
	if s.isRunning {
		s.runMutex.Unlock()
		return
	}
	s.isRunning = true
	s.runMutex.Unlock()

	log := logger.FromContext(s.ctx)
	log.Info("Starting Casbin auto sync")

	// Sync on startup if enabled
	if s.config.SyncOnStartup {
		if err := s.sync(); err != nil {
			log.Errorf("Failed to sync on startup: %v", err)
		}
	}

	if !s.config.Enabled {
		log.Info("Casbin auto sync is disabled")
		return
	}

	s.wg.Add(1)
	go s.run()
}

// Stop stops the auto sync goroutine
func (s *Syncer) Stop() {
	s.runMutex.Lock()
	if !s.isRunning {
		s.runMutex.Unlock()
		return
	}
	s.runMutex.Unlock()

	log := logger.FromContext(s.ctx)
	log.Info("Stopping Casbin auto sync")

	s.cancel()
	s.wg.Wait()

	s.runMutex.Lock()
	s.isRunning = false
	s.runMutex.Unlock()

	log.Info("Casbin auto sync stopped")
}

// TriggerSync manually triggers a sync
func (s *Syncer) TriggerSync() {
	select {
	case s.syncChan <- struct{}{}:
		// Triggered
	default:
		// Already pending
	}
}

// GetLastSyncTime returns the last sync time
func (s *Syncer) GetLastSyncTime() time.Time {
	s.syncMutex.RLock()
	defer s.syncMutex.RUnlock()
	return s.lastSync
}

// IsRunning returns whether the syncer is running
func (s *Syncer) IsRunning() bool {
	s.runMutex.RLock()
	defer s.runMutex.RUnlock()
	return s.isRunning
}

func (s *Syncer) run() {
	defer s.wg.Done()

	log := logger.FromContext(s.ctx)
	ticker := time.NewTicker(s.config.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			log.Info("Casbin sync goroutine stopped")
			return

		case <-ticker.C:
			if err := s.sync(); err != nil {
				log.Errorf("Failed to sync Casbin policies: %v", err)
			}

		case <-s.syncChan:
			log.Info("Manual sync triggered")
			if err := s.sync(); err != nil {
				log.Errorf("Failed to sync Casbin policies: %v", err)
			}
		}
	}
}

func (s *Syncer) sync() error {
	log := logger.FromContext(s.ctx)
	startTime := time.Now()

	log.Info("Starting Casbin policy sync from database")

	// Sync all policies and roles from database
	if err := s.manager.SyncAllFromDatabase(); err != nil {
		return err
	}

	// Update last sync time
	s.syncMutex.Lock()
	s.lastSync = time.Now()
	s.syncMutex.Unlock()

	duration := time.Since(startTime)
	log.Infof("Casbin policy sync completed in %s", duration)

	return nil
}

// DefaultSyncConfig returns the default sync configuration
func DefaultSyncConfig() SyncConfig {
	return SyncConfig{
		Enabled:       true,
		Interval:      5 * time.Minute, // Sync every 5 minutes
		SyncOnStartup: true,
	}
}

// DisabledSyncConfig returns a disabled sync configuration
func DisabledSyncConfig() SyncConfig {
	return SyncConfig{
		Enabled:       false,
		Interval:      0,
		SyncOnStartup: false,
	}
}

// QuickSyncConfig returns a quick sync configuration (for development)
func QuickSyncConfig() SyncConfig {
	return SyncConfig{
		Enabled:       true,
		Interval:      30 * time.Second, // Sync every 30 seconds
		SyncOnStartup: true,
	}
}
