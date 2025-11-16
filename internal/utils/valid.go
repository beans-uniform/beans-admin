package utils

import (
	"errors"
	"regexp"
	"strings"

	"beans/admin/global"
)

func IsValidatePage(page int) error {
	if page < 1 {
		return errors.New("page must be greater than 0")
	}
	return nil
}

func IsValidatePageSize(pageSize int) error {
	if pageSize < 1 {
		return errors.New("page_size must be greater than 0")
	}
	return nil
}

func IsValidUsername(username string) error {
	// check username length
	if len(username) < 3 || len(username) > 32 {
		return errors.New("username must be between 3 and 32 characters")
	}

	// check username format
	if !regexp.MustCompile(`^[a-zA-Z0-9_-]+$`).MatchString(username) {
		return errors.New("username must only contain letters, numbers, underscores, and hyphens, and cannot contain spaces")
	}

	return nil
}

func IsValidEmail(email string) error {
	if !regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`).MatchString(email) {
		return errors.New("email is invalid")
	}

	return nil
}

func IsValidPhone(phone string) error {
	if !regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(phone) {
		return errors.New("phone must be a valid Chinese mobile phone number")
	}

	return nil
}

func IsValidatePath(path string) error {
	if path == "" {
		return errors.New("path is required")
	}
	if len(path) > 128 {
		return errors.New("path must be less than or equal to 128 characters")
	}
	if !regexp.MustCompile(`^/[a-zA-Z0-9_/-]+$`).MatchString(path) {
		return errors.New("path must start with / and only contain letters, numbers, underscores, hyphens, and forward slashes")
	}
	return nil
}

func IsValidateMenuType(menuType int) error {
	if menuType < 1 || menuType > 3 {
		return errors.New("menu_type must be 1, 2, or 3")
	}
	return nil
}

func IsValidateUserStatus(status int) error {
	if status == 0 {
		return nil
	}
	if status != 1 && status != 2 {
		return errors.New("status must be 1 or 2")
	}
	return nil
}

func IsValidateRoleStatus(status int) error {
	if status == 0 {
		return nil
	}
	if status != 1 && status != 2 {
		return errors.New("status must be 1 or 2")
	}
	return nil
}

func IsValidateParentID(parentID int) error {
	if parentID < 0 {
		return errors.New("parent_id must be greater than or equal to 0")
	}
	return nil
}

func IsValidateSort(sort int) error {
	if sort < 0 {
		return errors.New("sort must be greater than or equal to 0")
	}
	return nil
}

func IsValidateLevel(level int) error {
	if level < 0 {
		return errors.New("level must be greater than or equal to 0")
	}
	return nil
}

func IsValidateMethod(method string) error {
	if ok, val := global.AllApiMethods[method]; !ok || !val {
		return errors.New("method must be one of " + strings.Join(GetKeys(global.AllApiMethods), ", "))
	}
	return nil
}
