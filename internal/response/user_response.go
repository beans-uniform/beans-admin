package response

import "time"

type UserInfoResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	RoleIDs   []int     `json:"role_ids,omitempty"`
	Roles     []string  `json:"roles,omitempty"`
}

type UserInfoResponseWithToken struct {
	UserInfoResponse
	Token string `json:"accessToken"`
}

type UserListResponse struct {
	BasePageResponse
	Items []*UserInfoResponse `json:"items"`
}
