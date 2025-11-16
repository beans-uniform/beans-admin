package model_core

type MenuType int

const (
	MenuTypeDirectory MenuType = 1
	MenuTypeMenu      MenuType = 2
	MenuTypeButton    MenuType = 3
)

type CoreMenus struct {
	CoreBaseModel
	Name      string   `gorm:"size:64;not null"`
	Title     string   `gorm:"size:64;not null"`
	Icon      string   `gorm:"size:64"`
	Path      string   `gorm:"size:128"`
	Component string   `gorm:"size:128"`
	Redirect  string   `gorm:"size:128"`
	ParentID  int      `gorm:"index"`
	Sort      int      `gorm:"default:0"`
	Level     int      `gorm:"default:0"`
	MenuType  MenuType `gorm:"default:1;comment:'1: directory, 2: menu, 3: button/action'"`
	IsHidden  bool     `gorm:"default:false"`
	IsCached  bool     `gorm:"default:false"`
	IsAffix   bool     `gorm:"default:false"`
	Status    int      `gorm:"default:1"`
}

func (CoreMenus) TableName() string {
	return "core_menus"
}
