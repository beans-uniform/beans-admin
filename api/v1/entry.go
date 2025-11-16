package v1

type ApiV1Group struct {
	AuthApi
	UserApi
	RoleApi
	RoleAssignApi
	MenuApi
	ApiApi
	LogsApi
}

var ApiV1GroupApp *ApiV1Group

func init() {
	ApiV1GroupApp = &ApiV1Group{
		AuthApi:       NewAuthApi(),
		UserApi:       NewUserApi(),
		RoleApi:       NewRoleApi(),
		RoleAssignApi: NewRoleAssignApi(),
		MenuApi:       NewMenuApi(),
		ApiApi:        NewApiApi(),
		LogsApi:       NewLogsApi(),
	}
}
