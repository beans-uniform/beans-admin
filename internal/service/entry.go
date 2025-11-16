package service

type ServiceGroup struct {
	AuthService
	UserService
	RoleService
	RoleAssignService
	MenuService
	ApiService
	OperationLogsService
}

var ServiceGroupApp *ServiceGroup

func init() {
	ServiceGroupApp = &ServiceGroup{
		AuthService:          NewAuthService(),
		UserService:          NewUserService(),
		RoleService:          NewRoleService(),
		RoleAssignService:    NewRoleAssignService(),
		MenuService:          NewMenuService(),
		ApiService:           NewApiService(),
		OperationLogsService: NewOperationLogsService(),
	}
}
