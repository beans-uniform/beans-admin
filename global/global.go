package global

import (
	"os"
	"strconv"
)

type globalSettings struct {
	RoleAssignMenusPhysicalDelete bool
	RoleAssignAPIsPhysicalDelete  bool
	RoleAssignUsersPhysicalDelete bool
}

var GSettings *globalSettings

func init() {
	GSettings = &globalSettings{
		RoleAssignMenusPhysicalDelete: true,
		RoleAssignAPIsPhysicalDelete:  true,
		RoleAssignUsersPhysicalDelete: true,
	}
	GSettings.RoleAssignMenusPhysicalDelete = getEnvBoolOrDefault("ROLE_ASSIGN_MENUS_PHYSICAL_DELETE", true)
	GSettings.RoleAssignAPIsPhysicalDelete = getEnvBoolOrDefault("ROLE_ASSIGN_APIS_PHYSICAL_DELETE", true)
	GSettings.RoleAssignUsersPhysicalDelete = getEnvBoolOrDefault("ROLE_ASSIGN_USERS_PHYSICAL_DELETE", true)
}

func getEnvBoolOrDefault(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
