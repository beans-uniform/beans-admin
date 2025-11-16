package casbin

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"beans/admin/internal/logger"
)

// UpdateType defines the type of permission update
type UpdateType string

const (
	UpdateTypeRolePolicy UpdateType = "role_policy" // Update role's API policies
	UpdateTypeUserRole   UpdateType = "user_role"   // Update user's roles
	UpdateTypeDeleteRole UpdateType = "delete_role" // Delete role
	UpdateTypeUpdateRole UpdateType = "update_role" // Update role
	UpdateTypeDeleteUser UpdateType = "delete_user" // Delete user
	UpdateTypeFullSync   UpdateType = "full_sync"   // Full sync all
)

// UpdateEvent represents a permission update event
type UpdateEvent struct {
	Type      UpdateType             `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// Updater handles immediate permission updates
type Updater struct {
	manager      *Manager
	updateChan   chan *UpdateEvent
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	isRunning    bool
	runMutex     sync.RWMutex
	batchSize    int
	batchTimeout time.Duration
}

// UpdaterConfig configures the updater
type UpdaterConfig struct {
	ChannelSize  int           // Size of update channel buffer
	BatchSize    int           // Max events to batch process
	BatchTimeout time.Duration // Max time to wait for batch
	WorkerCount  int           // Number of worker goroutines
}

// DefaultUpdaterConfig returns default updater configuration
func DefaultUpdaterConfig() UpdaterConfig {
	return UpdaterConfig{
		ChannelSize:  1000,
		BatchSize:    10,
		BatchTimeout: 100 * time.Millisecond,
		WorkerCount:  3,
	}
}

// NewUpdater creates a new permission updater
func NewUpdater(manager *Manager, config UpdaterConfig) *Updater {
	ctx, cancel := context.WithCancel(context.Background())
	return &Updater{
		manager:      manager,
		updateChan:   make(chan *UpdateEvent, config.ChannelSize),
		ctx:          ctx,
		cancel:       cancel,
		batchSize:    config.BatchSize,
		batchTimeout: config.BatchTimeout,
	}
}

// Start starts the updater workers
func (u *Updater) Start(workerCount int) {
	u.runMutex.Lock()
	if u.isRunning {
		u.runMutex.Unlock()
		return
	}
	u.isRunning = true
	u.runMutex.Unlock()

	log := logger.FromContext(u.ctx)
	log.Infof("Starting Casbin updater with %d workers", workerCount)

	for i := 0; i < workerCount; i++ {
		u.wg.Add(1)
		go u.worker(i)
	}
}

// Stop stops the updater workers
func (u *Updater) Stop() {
	u.runMutex.Lock()
	if !u.isRunning {
		u.runMutex.Unlock()
		return
	}
	u.runMutex.Unlock()

	log := logger.FromContext(u.ctx)
	log.Info("Stopping Casbin updater")

	u.cancel()
	close(u.updateChan)
	u.wg.Wait()

	u.runMutex.Lock()
	u.isRunning = false
	u.runMutex.Unlock()

	log.Info("Casbin updater stopped")
}

// IsRunning returns whether the updater is running
func (u *Updater) IsRunning() bool {
	u.runMutex.RLock()
	defer u.runMutex.RUnlock()
	return u.isRunning
}

// worker processes update events
func (u *Updater) worker(id int) {
	defer u.wg.Done()

	log := logger.FromContext(u.ctx)
	log.Infof("Casbin updater worker %d started", id)

	for {
		select {
		case <-u.ctx.Done():
			log.Infof("Casbin updater worker %d stopped", id)
			return

		case event, ok := <-u.updateChan:
			if !ok {
				log.Infof("Casbin updater worker %d channel closed", id)
				return
			}

			if err := u.processEvent(event); err != nil {
				log.Errorf("Worker %d failed to process event: %v", id, err)
			}
		}
	}
}

// processEvent processes a single update event
func (u *Updater) processEvent(event *UpdateEvent) error {
	log := logger.FromContext(u.ctx)
	startTime := time.Now()

	switch event.Type {
	case UpdateTypeRolePolicy:
		roleID, ok1 := event.Data["role_id"].(int)
		roleName, ok2 := event.Data["role_name"].(string)
		if !ok1 || !ok2 {
			return fmt.Errorf("invalid role_policy event data")
		}
		log.Infof("Updating role policy: role_id=%d, role_name=%s", roleID, roleName)
		if err := u.manager.SyncRolePolicies(roleID, roleName); err != nil {
			return fmt.Errorf("sync role policies: %w", err)
		}

	case UpdateTypeUserRole:
		userID, ok1 := event.Data["user_id"].(int)
		username, ok2 := event.Data["username"].(string)
		if !ok1 || !ok2 {
			return fmt.Errorf("invalid user_role event data")
		}
		log.Infof("Updating user roles: user_id=%d, username=%s", userID, username)
		if err := u.manager.SyncUserRoles(userID, username); err != nil {
			return fmt.Errorf("sync user roles: %w", err)
		}

	case UpdateTypeDeleteRole:
		roleName, ok := event.Data["role_name"].(string)
		if !ok {
			return fmt.Errorf("invalid delete_role event data")
		}
		log.Infof("Deleting role: role_name=%s", roleName)
		if err := u.manager.DeleteRole(roleName); err != nil {
			return fmt.Errorf("delete role: %w", err)
		}

	case UpdateTypeUpdateRole:
		roleID, ok1 := event.Data["role_id"].(int)
		roleName, ok2 := event.Data["role_name"].(string)
		if !ok1 || !ok2 {
			return fmt.Errorf("invalid update_role event data")
		}
		log.Infof("Updating role: role_id=%d, role_name=%s", roleID, roleName)
		if err := u.manager.SyncRolePolicies(roleID, roleName); err != nil {
			return fmt.Errorf("sync role policies: %w", err)
		}

	case UpdateTypeDeleteUser:
		username, ok := event.Data["username"].(string)
		if !ok {
			return fmt.Errorf("invalid delete_user event data")
		}
		log.Infof("Deleting user: username=%s", username)
		if _, err := u.manager.DeleteUser(username); err != nil {
			return fmt.Errorf("delete user: %w", err)
		}

	case UpdateTypeFullSync:
		log.Info("Performing full sync")
		if err := u.manager.SyncAllFromDatabase(); err != nil {
			return fmt.Errorf("full sync: %w", err)
		}

	default:
		return fmt.Errorf("unknown update type: %s", event.Type)
	}

	duration := time.Since(startTime)
	log.Infof("Event processed in %s: type=%s", duration, event.Type)

	return nil
}

// UpdateRolePolicy immediately updates a role's API policies
func (u *Updater) UpdateRolePolicy(roleID int, roleName string) error {
	event := &UpdateEvent{
		Type:      UpdateTypeRolePolicy,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"role_id":   roleID,
			"role_name": roleName,
		},
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// UpdateUserRole immediately updates a user's roles
func (u *Updater) UpdateUserRole(userID int, username string) error {
	event := &UpdateEvent{
		Type:      UpdateTypeUserRole,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"user_id":  userID,
			"username": username,
		},
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// DeleteRole immediately deletes a role from Casbin
func (u *Updater) DeleteRole(roleName string) error {
	event := &UpdateEvent{
		Type:      UpdateTypeDeleteRole,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"role_name": roleName,
		},
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// UpdateRole immediately updates a role from Casbin
func (u *Updater) UpdateRole(roleID int, roleName string) error {
	event := &UpdateEvent{
		Type:      UpdateTypeUpdateRole,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"role_id":   roleID,
			"role_name": roleName,
		},
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// DeleteUser immediately deletes a user from Casbin
func (u *Updater) DeleteUser(username string) error {
	event := &UpdateEvent{
		Type:      UpdateTypeDeleteUser,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"username": username,
		},
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// TriggerFullSync triggers a full sync of all policies
func (u *Updater) TriggerFullSync() error {
	event := &UpdateEvent{
		Type:      UpdateTypeFullSync,
		Timestamp: time.Now(),
		Data:      map[string]interface{}{},
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// SendEvent sends a custom update event
func (u *Updater) SendEvent(event *UpdateEvent) error {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	select {
	case u.updateChan <- event:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending update event")
	}
}

// GetChannelLen returns the current length of update channel
func (u *Updater) GetChannelLen() int {
	return len(u.updateChan)
}

// GetChannelCap returns the capacity of update channel
func (u *Updater) GetChannelCap() int {
	return cap(u.updateChan)
}

// MarshalEvent marshals an update event to JSON
func MarshalEvent(event *UpdateEvent) ([]byte, error) {
	return json.Marshal(event)
}

// UnmarshalEvent unmarshals an update event from JSON
func UnmarshalEvent(data []byte) (*UpdateEvent, error) {
	var event UpdateEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

// Immediate sync methods (blocking, for critical operations)

// ImmediateUpdateRolePolicy immediately and synchronously updates role policy
func (u *Updater) ImmediateUpdateRolePolicy(roleID int, roleName string) error {
	log := logger.FromContext(u.ctx)
	log.Infof("Immediate update role policy: role_id=%d, role_name=%s", roleID, roleName)
	return u.manager.SyncRolePolicies(roleID, roleName)
}

// ImmediateUpdateUserRole immediately and synchronously updates user role
func (u *Updater) ImmediateUpdateUserRole(userID int, username string) error {
	log := logger.FromContext(u.ctx)
	log.Infof("Immediate update user role: user_id=%d, username=%s", userID, username)
	return u.manager.SyncUserRoles(userID, username)
}

// ImmediateDeleteRole immediately and synchronously deletes role
func (u *Updater) ImmediateDeleteRole(roleName string) error {
	log := logger.FromContext(u.ctx)
	log.Infof("Immediate delete role: role_name=%s", roleName)
	return u.manager.DeleteRole(roleName)
}

// ImmediateUpdateRole immediately and synchronously updates role
func (u *Updater) ImmediateUpdateRole(roleID int, roleName string) error {
	log := logger.FromContext(u.ctx)
	log.Infof("Immediate update role: role_id=%d, role_name=%s", roleID, roleName)
	return u.manager.SyncRolePolicies(roleID, roleName)
}

// ImmediateDeleteUser immediately and synchronously deletes user
func (u *Updater) ImmediateDeleteUser(username string) error {
	log := logger.FromContext(u.ctx)
	log.Infof("Immediate delete user: username=%s", username)
	_, err := u.manager.DeleteUser(username)
	return err
}

// ImmediateFullSync immediately and synchronously performs full sync
func (u *Updater) ImmediateFullSync() error {
	log := logger.FromContext(u.ctx)
	log.Info("Immediate full sync")
	return u.manager.SyncAllFromDatabase()
}
