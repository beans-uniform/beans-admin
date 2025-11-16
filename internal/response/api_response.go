package response

import "time"

type ApiInfoResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Method      string    `json:"method"`
	Group       string    `json:"group"`
	Status      int       `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ApiListResponse struct {
	BasePageResponse
	Items []*ApiInfoResponse `json:"items"`
}
