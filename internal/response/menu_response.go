package response

type MenuInfoResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	Icon      string `json:"icon"`
	Path      string `json:"path"`
	Component string `json:"component"`
	ParentID  int    `json:"parent_id"`
	Sort      int    `json:"sort"`
	Level     int    `json:"level"`
	MenuType  int    `json:"menu_type"`
	IsHidden  bool   `json:"is_hidden"`
}

type MenuListResponse struct {
	BasePageResponse
	Items []*MenuInfoResponse `json:"items"`
}

type MenuTreeNode struct {
	ID        int             `json:"id"`
	Name      string          `json:"name"`
	Title     string          `json:"title"`
	Icon      string          `json:"icon"`
	Path      string          `json:"path"`
	Component string          `json:"component"`
	MenuType  int             `json:"menu_type"`
	IsHidden  bool            `json:"is_hidden"`
	IsCached  bool            `json:"is_cached"`
	IsAffix   bool            `json:"is_affix"`
	Status    int             `json:"status"`
	Children  []*MenuTreeNode `json:"children"`
}

type MenuTreeResponse struct {
	Root *MenuTreeNode `json:"root"`
}
