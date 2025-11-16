package request

type AssignMenusToRoleRequest struct {
	// RoleID  int   `json:"role_id" binding:"required"`
	MenuIDs []int `json:"menu_ids" binding:"required"`
}

type AssignAPIsToRoleRequest struct {
	// RoleID int   `json:"role_id" binding:"required"`
	APIIDs []int `json:"api_ids" binding:"required"`
}

type AssignPermissionsToRoleRequest struct {
	// RoleID        int   `json:"role_id" binding:"required"`
	PermissionIDs []int `json:"permission_ids" binding:"required"`
}
