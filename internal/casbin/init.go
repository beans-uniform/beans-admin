package casbin

import (
	"fmt"

	"beans/admin/internal/dao"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

type Manager struct {
	enforcer *casbin.Enforcer
	db       *gorm.DB
}

func Init(db *dao.DbWrapper, modelPath string) (*casbin.Enforcer, error) {
	adapter, err := gormadapter.NewAdapterByDB(db.GetDB())
	if err != nil {
		return nil, fmt.Errorf("failed to create casbin adapter: %w", err)
	}

	e, err := casbin.NewEnforcer(modelPath, adapter)
	if err != nil {
		return nil, fmt.Errorf("failed to create enforcer: %w", err)
	}

	err = e.LoadPolicy()
	if err != nil {
		return nil, fmt.Errorf("failed to load policy: %w", err)
	}

	return e, nil
}

func NewManager(enforcer *casbin.Enforcer, db *gorm.DB) *Manager {
	return &Manager{
		enforcer: enforcer,
		db:       db,
	}
}

// CheckPermission checks if a user has permission to access a resource
func (m *Manager) CheckPermission(username, path, method string) (bool, error) {
	return m.enforcer.Enforce(username, path, method)
}

// AddPolicy adds a permission policy for a role
func (m *Manager) AddPolicy(role, path, method string) (bool, error) {
	return m.enforcer.AddPolicy(role, path, method)
}

// RemovePolicy removes a permission policy
func (m *Manager) RemovePolicy(role, path, method string) (bool, error) {
	return m.enforcer.RemovePolicy(role, path, method)
}

// AddRoleForUser assigns a role to a user
func (m *Manager) AddRoleForUser(username, role string) (bool, error) {
	return m.enforcer.AddGroupingPolicy(username, role)
}

// RemoveRoleForUser removes a role from a user
func (m *Manager) RemoveRoleForUser(username, role string) (bool, error) {
	return m.enforcer.RemoveGroupingPolicy(username, role)
}

// removes all roles from a user
func (m *Manager) RemoveAllRolesFromUser(username string) (bool, error) {
	return m.enforcer.RemoveGroupingPolicy(username)
}

// GetRolesForUser gets all roles for a user
func (m *Manager) GetRolesForUser(username string) []string {
	roles, _ := m.enforcer.GetRolesForUser(username)
	return roles
}

// GetUsersForRole gets all users that have a role
func (m *Manager) GetUsersForRole(role string) []string {
	users, _ := m.enforcer.GetUsersForRole(role)
	return users
}

// GetPermissionsForRole gets all permissions for a role
func (m *Manager) GetPermissionsForRole(role string) ([][]string, error) {
	return m.enforcer.GetFilteredPolicy(0, role)
}

// DeleteRole deletes a role and all its policies
func (m *Manager) DeleteRole(role string) error {
	_, err := m.enforcer.DeleteRole(role)
	return err
}

// DeleteUser deletes a user and all its role assignments
func (m *Manager) DeleteUser(username string) (bool, error) {
	return m.enforcer.DeleteUser(username)
}

// UpdateRoleForUser updates user's roles (remove old, add new)
func (m *Manager) UpdateRoleForUser(username string, oldRole, newRole string) error {
	if _, err := m.RemoveRoleForUser(username, oldRole); err != nil {
		return err
	}
	if _, err := m.AddRoleForUser(username, newRole); err != nil {
		return err
	}
	return m.enforcer.SavePolicy()
}

// BatchAddPolicies adds multiple policies at once
func (m *Manager) BatchAddPolicies(policies [][]string) (bool, error) {
	return m.enforcer.AddPolicies(policies)
}

// BatchRemovePolicies removes multiple policies at once
func (m *Manager) BatchRemovePolicies(policies [][]string) (bool, error) {
	return m.enforcer.RemovePolicies(policies)
}

// ClearPoliciesForRole removes all policies for a role
func (m *Manager) ClearPoliciesForRole(role string) (bool, error) {
	return m.enforcer.RemoveFilteredPolicy(0, role)
}

// SyncRolePolicies syncs role policies from database (role_apis table)
func (m *Manager) SyncRolePolicies(roleID int, roleName string) error {
	// Get APIs for this role from database
	var apis []struct {
		Path   string
		Method string
	}

	err := m.db.Table("core_apis").
		Select("core_apis.path, core_apis.method").
		Joins("JOIN core_role_apis ON core_apis.id = core_role_apis.api_id").
		Where("core_role_apis.role_id = ? AND core_role_apis.deleted_at IS NULL", roleID).
		Where("core_apis.deleted_at IS NULL").
		Scan(&apis).Error

	if err != nil {
		return fmt.Errorf("failed to get APIs for role: %w", err)
	}

	// Clear existing policies for this role
	if _, err := m.ClearPoliciesForRole(roleName); err != nil {
		return fmt.Errorf("failed to clear policies: %w", err)
	}

	// Add new policies
	if len(apis) > 0 {
		policies := make([][]string, 0, len(apis))
		for _, api := range apis {
			policies = append(policies, []string{roleName, api.Path, api.Method})
		}
		if _, err := m.BatchAddPolicies(policies); err != nil {
			return fmt.Errorf("failed to add policies: %w", err)
		}
	}

	return m.enforcer.SavePolicy()
}

// SyncUserRoles syncs user roles from database (user_roles table)
func (m *Manager) SyncUserRoles(userID int, username string) error {
	// Get roles for this user from database
	var roleNames []string

	err := m.db.Table("core_roles").
		Select("core_roles.name").
		Joins("JOIN core_user_roles ON core_roles.id = core_user_roles.role_id").
		Where("core_user_roles.user_id = ? AND core_user_roles.deleted_at IS NULL", userID).
		Where("core_roles.deleted_at IS NULL").
		Pluck("name", &roleNames).Error

	if err != nil {
		return fmt.Errorf("failed to get roles for user: %w", err)
	}

	// Remove all existing roles for this user
	if _, err := m.enforcer.DeleteRolesForUser(username); err != nil {
		return fmt.Errorf("failed to delete roles: %w", err)
	}

	// Add new roles
	for _, roleName := range roleNames {
		if _, err := m.AddRoleForUser(username, roleName); err != nil {
			return fmt.Errorf("failed to add role %s: %w", roleName, err)
		}
	}

	return m.enforcer.SavePolicy()
}

// SyncAllFromDatabase syncs all policies and roles from database
func (m *Manager) SyncAllFromDatabase() error {
	// Clear all policies and roles
	m.enforcer.ClearPolicy()

	// Sync all role policies
	var roles []struct {
		ID   int
		Name string
	}

	if err := m.db.Table("core_roles").
		Select("id, name").
		Where("deleted_at IS NULL").
		Scan(&roles).Error; err != nil {
		return fmt.Errorf("failed to get roles: %w", err)
	}

	for _, role := range roles {
		if err := m.SyncRolePolicies(role.ID, role.Name); err != nil {
			return fmt.Errorf("failed to sync role %s: %w", role.Name, err)
		}
	}

	// Sync all user roles
	var users []struct {
		ID       int
		Username string
	}

	if err := m.db.Table("core_users").
		Select("id, username").
		Where("deleted_at IS NULL").
		Scan(&users).Error; err != nil {
		return fmt.Errorf("failed to get users: %w", err)
	}

	for _, user := range users {
		if err := m.SyncUserRoles(user.ID, user.Username); err != nil {
			return fmt.Errorf("failed to sync user %s: %w", user.Username, err)
		}
	}

	return nil
}

// LoadPolicy reloads policy from database
func (m *Manager) LoadPolicy() error {
	return m.enforcer.LoadPolicy()
}

// SavePolicy saves policy to database
func (m *Manager) SavePolicy() error {
	return m.enforcer.SavePolicy()
}
