package response

import "time"

type RoleInfoResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description string    `json:"description"`
	ParentID    int       `json:"parent_id"`
	Level       int       `json:"level"`
	Status      int       `json:"status"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`

	MenuIDs       []int `json:"menu_ids"`
	APIIDs        []int `json:"api_ids"`
	PermissionIDs []int `json:"permission_ids"`
}

type RoleListResponse struct {
	BasePageResponse
	Items []*RoleInfoResponse `json:"items"`
}
