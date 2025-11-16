package casbin

// Example usage of Casbin Manager

/*
// Initialize Casbin
enforcer, err := casbin.Init(db, "rbac_model.conf")
if err != nil {
    log.Fatal(err)
}

manager := casbin.NewManager(enforcer, db.GetDB())

// ============================================
// 1. Check Permission
// ============================================
hasPermission, err := manager.CheckPermission("alice", "/api/v1/users", "GET")
if err != nil {
    log.Error(err)
}
if hasPermission {
    // Allow access
} else {
    // Deny access
}

// ============================================
// 2. Add/Remove Policies
// ============================================

// Add a single policy
manager.AddPolicy("admin", "/api/v1/users/*", "GET")
manager.AddPolicy("admin", "/api/v1/users/*", "POST")

// Remove a policy
manager.RemovePolicy("admin", "/api/v1/users/*", "DELETE")

// Batch add policies
policies := [][]string{
    {"manager", "/api/v1/users", "GET"},
    {"manager", "/api/v1/roles", "GET"},
    {"manager", "/api/v1/menus", "GET"},
}
manager.BatchAddPolicies(policies)

// Clear all policies for a role
manager.ClearPoliciesForRole("guest")

// ============================================
// 3. Manage User Roles
// ============================================

// Add role to user
manager.AddRoleForUser("alice", "admin")
manager.AddRoleForUser("bob", "manager")

// Remove role from user
manager.RemoveRoleForUser("alice", "guest")

// Get all roles for a user
roles := manager.GetRolesForUser("alice")
// Returns: ["admin", "manager"]

// Get all users for a role
users := manager.GetUsersForRole("admin")
// Returns: ["alice", "charlie"]

// Update user's role
manager.UpdateRoleForUser("bob", "guest", "manager")

// ============================================
// 4. Query Permissions
// ============================================

// Get all permissions for a role
permissions, err := manager.GetPermissionsForRole("admin")
// Returns: [["admin", "/api/v1/users/*", "GET"], ["admin", "/api/v1/users/*", "POST"]]

// ============================================
// 5. Delete Operations
// ============================================

// Delete a role and all its policies
manager.DeleteRole("temp_role")

// Delete a user and all its role assignments
manager.DeleteUser("temp_user")

// ============================================
// 6. Sync with Database
// ============================================

// Sync role policies from core_role_apis table
manager.SyncRolePolicies(roleID, "admin")

// Sync user roles from core_user_roles table
manager.SyncUserRoles(userID, "alice")

// Sync everything from database
manager.SyncAllFromDatabase()

// ============================================
// 7. Reload/Save Policy
// ============================================

// Reload policy from database
manager.LoadPolicy()

// Save policy to database
manager.SavePolicy()

// ============================================
// 8. Integration with Service Layer
// ============================================

// In role service, after assigning APIs to role:
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 1. Update core_role_apis table
    err := dao.AssignAPIsToRole(db, roleID, apiIDs)
    if err != nil {
        return err
    }

    // 2. Sync to Casbin
    role, _ := dao.GetRoleWithID(db, roleID)
    err = casbinManager.SyncRolePolicies(roleID, role.Name)
    if err != nil {
        return err
    }

    return nil
}

// In user service, after assigning roles to user:
func (s *userService) AssignRolesToUser(ctx context.Context, userID int, roleIDs []int) error {
    // 1. Update core_user_roles table
    err := dao.AssignRolesToUser(db, userID, roleIDs)
    if err != nil {
        return err
    }

    // 2. Sync to Casbin
    user, _ := dao.GetUserWithID(db, userID)
    err = casbinManager.SyncUserRoles(userID, user.Username)
    if err != nil {
        return err
    }

    return nil
}

// ============================================
// 9. Middleware Integration
// ============================================

func PermissionMiddleware(manager *casbin.Manager) gin.HandlerFunc {
    return func(c *gin.Context) {
        username := c.GetString("username")
        path := c.Request.URL.Path
        method := c.Request.Method

        hasPermission, err := manager.CheckPermission(username, path, method)
        if err != nil {
            c.JSON(500, gin.H{"error": "permission check failed"})
            c.Abort()
            return
        }

        if !hasPermission {
            c.JSON(403, gin.H{"error": "permission denied"})
            c.Abort()
            return
        }

        c.Next()
    }
}

// Usage in router:
// r.Use(PermissionMiddleware(casbinManager))

// ============================================
// 10. Database Schema Reference
// ============================================

// casbin_rule table structure:
// - ptype: "p" (policy) or "g" (grouping/role)
// - v0: subject (username or role)
// - v1: object (resource path)
// - v2: action (HTTP method)

// Policy examples in casbin_rule:
// ptype | v0      | v1                | v2
// ------|---------|-------------------|------
// p     | admin   | /api/v1/users/*   | GET
// p     | admin   | /api/v1/users/*   | POST
// p     | manager | /api/v1/users     | GET
// g     | alice   | admin             |
// g     | bob     | manager           |

// core_role_apis table:
// - role_id: references core_roles.id
// - api_id: references core_apis.id

// core_apis table:
// - path: API endpoint path
// - method: HTTP method (GET, POST, PUT, DELETE)

// core_user_roles table:
// - user_id: references core_users.id
// - role_id: references core_roles.id

*/

