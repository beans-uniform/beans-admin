package casbin

import (
	"fmt"
	"log"
)

// DebugUserPermissions prints all permissions for a user (for debugging)
func (m *Manager) DebugUserPermissions(username string) {
	log.Printf("=== Debug User Permissions: %s ===", username)

	// Get user's roles
	roles := m.GetRolesForUser(username)
	log.Printf("User roles: %v", roles)

	// Get permissions for each role
	for _, role := range roles {
		permissions, err := m.GetPermissionsForRole(role)
		if err != nil {
			log.Printf("Failed to get permissions for role %s: %v", role, err)
			continue
		}
		log.Printf("Role %s permissions: %v", role, permissions)
	}

	// Get all grouping policies (user-role mappings)
	groupings, _ := m.enforcer.GetGroupingPolicy()
	log.Printf("All grouping policies: %v", groupings)

	// Get all policies (role-permission mappings)
	policies, _ := m.enforcer.GetPolicy()
	log.Printf("All policies: %v", policies)

	log.Printf("=== End Debug ===")
}

// DebugCheckPermission checks permission with detailed logging
func (m *Manager) DebugCheckPermission(username, path, method string) (bool, error) {
	log.Printf("=== Debug Check Permission ===")
	log.Printf("Username: %s", username)
	log.Printf("Path: %s", path)
	log.Printf("Method: %s", method)

	// Get user's roles
	roles := m.GetRolesForUser(username)
	log.Printf("User roles: %v", roles)

	// Check each role's permissions
	for _, role := range roles {
		permissions, err := m.GetPermissionsForRole(role)
		if err != nil {
			log.Printf("Failed to get permissions for role %s: %v", role, err)
			continue
		}
		log.Printf("Role %s permissions: %v", role, permissions)

		// Check if any permission matches
		for _, perm := range permissions {
			if len(perm) >= 3 {
				log.Printf("Checking permission: role=%s, path=%s, method=%s", perm[0], perm[1], perm[2])
			}
		}
	}

	// Do actual check
	hasPermission, err := m.enforcer.Enforce(username, path, method)
	if err != nil {
		log.Printf("Enforce error: %v", err)
		return false, err
	}

	log.Printf("Permission check result: %v", hasPermission)
	log.Printf("=== End Debug ===")

	return hasPermission, nil
}

// VerifySync verifies that database and Casbin are in sync
func (m *Manager) VerifySync(userID int, username string) error {
	log.Printf("=== Verify Sync for user: %s (ID: %d) ===", username, userID)

	// Get roles from database
	var dbRoleNames []string
	err := m.db.Table("core_roles").
		Select("core_roles.name").
		Joins("JOIN core_user_roles ON core_roles.id = core_user_roles.role_id").
		Where("core_user_roles.user_id = ? AND core_user_roles.deleted_at IS NULL", userID).
		Where("core_roles.deleted_at IS NULL").
		Pluck("name", &dbRoleNames).Error

	if err != nil {
		log.Printf("Failed to get roles from database: %v", err)
		return err
	}
	log.Printf("Roles from database: %v", dbRoleNames)

	// Get roles from Casbin
	casbinRoles := m.GetRolesForUser(username)
	log.Printf("Roles from Casbin: %v", casbinRoles)

	// Compare
	if len(dbRoleNames) != len(casbinRoles) {
		log.Printf("Role count mismatch! DB: %d, Casbin: %d", len(dbRoleNames), len(casbinRoles))
	}

	// Check each DB role exists in Casbin
	for _, dbRole := range dbRoleNames {
		found := false
		for _, casbinRole := range casbinRoles {
			if dbRole == casbinRole {
				found = true
				break
			}
		}
		if !found {
			log.Printf("Role %s exists in DB but not in Casbin!", dbRole)
		} else {
			log.Printf("✓ Role %s is synced", dbRole)
		}
	}

	log.Printf("=== End Verify ===")
	return nil
}

// PrintAllPolicies prints all policies and groupings (for debugging)
func (m *Manager) PrintAllPolicies() {
	log.Printf("=== All Casbin Policies ===")

	// Print all grouping policies (user-role mappings)
	groupings, _ := m.enforcer.GetGroupingPolicy()
	log.Printf("Total grouping policies: %d", len(groupings))
	for i, g := range groupings {
		if len(g) >= 2 {
			log.Printf("  [%d] User: %s -> Role: %s", i+1, g[0], g[1])
		}
	}

	// Print all policies (role-permission mappings)
	policies, _ := m.enforcer.GetPolicy()
	log.Printf("Total policies: %d", len(policies))
	for i, p := range policies {
		if len(p) >= 3 {
			log.Printf("  [%d] Role: %s -> Path: %s, Method: %s", i+1, p[0], p[1], p[2])
		}
	}

	log.Printf("=== End Policies ===")
}

// TestPermission tests if a specific permission check works
func (m *Manager) TestPermission(username, path, method string) string {
	result := fmt.Sprintf("Testing permission for user: %s, path: %s, method: %s\n", username, path, method)

	// Get roles
	roles := m.GetRolesForUser(username)
	result += fmt.Sprintf("User roles: %v\n", roles)

	// Check permission
	hasPermission, err := m.enforcer.Enforce(username, path, method)
	if err != nil {
		result += fmt.Sprintf("ERROR: Enforce failed: %v\n", err)
		return result
	}

	result += fmt.Sprintf("Permission check result: %v\n", hasPermission)

	if !hasPermission {
		result += "\nDEBUG: Checking why permission denied...\n"

		// Check if user has any roles
		if len(roles) == 0 {
			result += "  - User has no roles assigned\n"
		} else {
			// Check each role's permissions
			for _, role := range roles {
				permissions, _ := m.GetPermissionsForRole(role)
				result += fmt.Sprintf("  - Role '%s' has %d permissions\n", role, len(permissions))

				// Check if any permission matches
				matched := false
				for _, perm := range permissions {
					if len(perm) >= 3 && perm[2] == method {
						result += fmt.Sprintf("    * Path pattern: %s (method: %s)\n", perm[1], perm[2])
						// Simple check if path matches
						if perm[1] == path || perm[1] == "*" {
							matched = true
							result += fmt.Sprintf("      ✓ This should match! But Casbin says no.\n")
						}
					}
				}
				if !matched {
					result += fmt.Sprintf("    ✗ No matching permission found for path: %s, method: %s\n", path, method)
				}
			}
		}
	} else {
		result += "✓ Permission granted!\n"
	}

	log.Print(result)
	return result
}
