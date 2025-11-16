# 数据完整性维护指南

## 概述

由于本系统采用无外键约束设计，数据完整性需要在应用层严格保证。本文档提供了维护数据完整性的最佳实践和代码示例。

---

## 核心原则

### 1. 删除操作前检查关联数据

在删除任何记录前，必须检查是否存在关联数据。

### 2. 优先使用软删除

对于核心业务表，优先使用软删除（设置 `deleted_at`），而不是物理删除。

### 3. 使用事务保证一致性

涉及多表操作时，必须使用数据库事务。

### 4. 定期数据完整性检查

定期运行数据完整性检查脚本，发现并修复孤立数据。

---

## 删除操作最佳实践

### 1. 删除用户

```go
// DeleteUser - Safe user deletion with integrity checks
func DeleteUser(ctx context.Context, userID int) error {
    return db.Transaction(func(tx *gorm.DB) error {
        // Step 1: Check if user exists
        var user User
        if err := tx.Where("id = ? AND deleted_at IS NULL", userID).First(&user).Error; err != nil {
            return fmt.Errorf("user not found: %w", err)
        }
        
        // Step 2: Check if user is system user (cannot be deleted)
        if user.IsSystem {
            return errors.New("system user cannot be deleted")
        }
        
        // Step 3: Soft delete user roles
        if err := tx.Model(&UserRole{}).
            Where("user_id = ?", userID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete user roles: %w", err)
        }
        
        // Step 4: Soft delete user (not physically delete)
        if err := tx.Model(&User{}).
            Where("id = ?", userID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete user: %w", err)
        }
        
        // Step 5: Log the operation
        AuditLog(ctx, "user.delete", fmt.Sprintf("user_id=%d", userID))
        
        return nil
    })
}
```

### 2. 删除角色

```go
// DeleteRole - Safe role deletion with integrity checks
func DeleteRole(ctx context.Context, roleID int) error {
    return db.Transaction(func(tx *gorm.DB) error {
        // Step 1: Check if role exists
        var role Role
        if err := tx.Where("id = ? AND deleted_at IS NULL", roleID).First(&role).Error; err != nil {
            return fmt.Errorf("role not found: %w", err)
        }
        
        // Step 2: Check if role is system role (cannot be deleted)
        if role.IsSystem {
            return errors.New("system role cannot be deleted")
        }
        
        // Step 3: Check if role is assigned to any users
        var userCount int64
        if err := tx.Model(&UserRole{}).
            Where("role_id = ? AND deleted_at IS NULL", roleID).
            Count(&userCount).Error; err != nil {
            return fmt.Errorf("failed to check user roles: %w", err)
        }
        
        if userCount > 0 {
            return fmt.Errorf("cannot delete role: assigned to %d users", userCount)
        }
        
        // Step 4: Check if role has child roles
        var childCount int64
        if err := tx.Model(&Role{}).
            Where("parent_id = ? AND deleted_at IS NULL", roleID).
            Count(&childCount).Error; err != nil {
            return fmt.Errorf("failed to check child roles: %w", err)
        }
        
        if childCount > 0 {
            return fmt.Errorf("cannot delete role: has %d child roles", childCount)
        }
        
        // Step 5: Soft delete role permissions
        if err := tx.Model(&RolePermission{}).
            Where("role_id = ?", roleID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete role permissions: %w", err)
        }
        
        // Step 6: Soft delete role menus
        if err := tx.Model(&RoleMenu{}).
            Where("role_id = ?", roleID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete role menus: %w", err)
        }
        
        // Step 7: Soft delete role APIs
        if err := tx.Model(&RoleAPI{}).
            Where("role_id = ?", roleID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete role APIs: %w", err)
        }
        
        // Step 8: Soft delete role data scopes
        if err := tx.Model(&RoleDataScope{}).
            Where("role_id = ?", roleID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete role data scopes: %w", err)
        }
        
        // Step 9: Delete Casbin policies
        if err := DeleteCasbinPoliciesByRole(roleID); err != nil {
            return fmt.Errorf("failed to delete casbin policies: %w", err)
        }
        
        // Step 10: Soft delete role
        if err := tx.Model(&Role{}).
            Where("id = ?", roleID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete role: %w", err)
        }
        
        // Step 11: Log the operation
        AuditLog(ctx, "role.delete", fmt.Sprintf("role_id=%d", roleID))
        
        return nil
    })
}
```

### 3. 删除菜单

```go
// DeleteMenu - Safe menu deletion with integrity checks
func DeleteMenu(ctx context.Context, menuID int) error {
    return db.Transaction(func(tx *gorm.DB) error {
        // Step 1: Check if menu exists
        var menu Menu
        if err := tx.Where("id = ? AND deleted_at IS NULL", menuID).First(&menu).Error; err != nil {
            return fmt.Errorf("menu not found: %w", err)
        }
        
        // Step 2: Check if menu has child menus
        var childCount int64
        if err := tx.Model(&Menu{}).
            Where("parent_id = ? AND deleted_at IS NULL", menuID).
            Count(&childCount).Error; err != nil {
            return fmt.Errorf("failed to check child menus: %w", err)
        }
        
        if childCount > 0 {
            return fmt.Errorf("cannot delete menu: has %d child menus", childCount)
        }
        
        // Step 3: Soft delete menu buttons
        if err := tx.Model(&MenuButton{}).
            Where("menu_id = ?", menuID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete menu buttons: %w", err)
        }
        
        // Step 4: Soft delete role menus
        if err := tx.Model(&RoleMenu{}).
            Where("menu_id = ?", menuID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete role menus: %w", err)
        }
        
        // Step 5: Soft delete menu
        if err := tx.Model(&Menu{}).
            Where("id = ?", menuID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to delete menu: %w", err)
        }
        
        // Step 6: Clear cache
        ClearMenuCache()
        
        // Step 7: Log the operation
        AuditLog(ctx, "menu.delete", fmt.Sprintf("menu_id=%d", menuID))
        
        return nil
    })
}
```

---

## 批量操作最佳实践

### 批量分配角色给用户

```go
// AssignRolesToUser - Batch assign roles to user
func AssignRolesToUser(ctx context.Context, userID int, roleIDs []int) error {
    return db.Transaction(func(tx *gorm.DB) error {
        // Step 1: Verify user exists
        var user User
        if err := tx.Where("id = ? AND deleted_at IS NULL", userID).First(&user).Error; err != nil {
            return fmt.Errorf("user not found: %w", err)
        }
        
        // Step 2: Verify all roles exist
        var roles []Role
        if err := tx.Where("id IN ? AND deleted_at IS NULL", roleIDs).Find(&roles).Error; err != nil {
            return fmt.Errorf("failed to query roles: %w", err)
        }
        
        if len(roles) != len(roleIDs) {
            return errors.New("some roles not found")
        }
        
        // Step 3: Remove old role assignments (soft delete)
        if err := tx.Model(&UserRole{}).
            Where("user_id = ?", userID).
            Update("deleted_at", time.Now()).Error; err != nil {
            return fmt.Errorf("failed to remove old roles: %w", err)
        }
        
        // Step 4: Create new role assignments
        userRoles := make([]UserRole, len(roleIDs))
        now := time.Now()
        for i, roleID := range roleIDs {
            userRoles[i] = UserRole{
                UserID:    userID,
                RoleID:    roleID,
                CreatedAt: now,
                UpdatedAt: now,
            }
        }
        
        if err := tx.Create(&userRoles).Error; err != nil {
            return fmt.Errorf("failed to assign roles: %w", err)
        }
        
        // Step 5: Update Casbin policies
        if err := UpdateUserCasbinPolicies(userID, roleIDs); err != nil {
            return fmt.Errorf("failed to update casbin policies: %w", err)
        }
        
        // Step 6: Clear user permission cache
        ClearUserPermissionCache(userID)
        
        // Step 7: Log the operation
        AuditLog(ctx, "user.assign_roles", 
            fmt.Sprintf("user_id=%d, role_ids=%v", userID, roleIDs))
        
        return nil
    })
}
```

---

## 数据完整性检查脚本

### 1. 检查孤立的用户角色关系

```sql
-- Find orphaned user_roles (user not exists)
SELECT ur.id, ur.user_id, ur.role_id
FROM core_user_roles ur
LEFT JOIN core_users u ON ur.user_id = u.id AND u.deleted_at IS NULL
WHERE ur.deleted_at IS NULL
  AND u.id IS NULL;

-- Find orphaned user_roles (role not exists)
SELECT ur.id, ur.user_id, ur.role_id
FROM core_user_roles ur
LEFT JOIN core_roles r ON ur.role_id = r.id AND r.deleted_at IS NULL
WHERE ur.deleted_at IS NULL
  AND r.id IS NULL;
```

### 2. 检查孤立的角色权限关系

```sql
-- Find orphaned role_permissions (role not exists)
SELECT rp.id, rp.role_id, rp.permission_id
FROM core_role_permissions rp
LEFT JOIN core_roles r ON rp.role_id = r.id AND r.deleted_at IS NULL
WHERE rp.deleted_at IS NULL
  AND r.id IS NULL;

-- Find orphaned role_permissions (permission not exists)
SELECT rp.id, rp.role_id, rp.permission_id
FROM core_role_permissions rp
LEFT JOIN core_permissions p ON rp.permission_id = p.id AND p.deleted_at IS NULL
WHERE rp.deleted_at IS NULL
  AND p.id IS NULL;
```

### 3. 检查孤立的菜单按钮

```sql
-- Find orphaned menu_buttons (menu not exists)
SELECT mb.id, mb.menu_id, mb.name
FROM core_menu_buttons mb
LEFT JOIN core_menus m ON mb.menu_id = m.id AND m.deleted_at IS NULL
WHERE mb.deleted_at IS NULL
  AND m.id IS NULL;
```

### 4. 自动清理孤立数据

```sql
-- Clean orphaned user_roles
UPDATE core_user_roles ur
SET deleted_at = NOW()
WHERE ur.deleted_at IS NULL
  AND (
    NOT EXISTS (SELECT 1 FROM core_users u WHERE u.id = ur.user_id AND u.deleted_at IS NULL)
    OR NOT EXISTS (SELECT 1 FROM core_roles r WHERE r.id = ur.role_id AND r.deleted_at IS NULL)
  );

-- Clean orphaned role_permissions
UPDATE core_role_permissions rp
SET deleted_at = NOW()
WHERE rp.deleted_at IS NULL
  AND (
    NOT EXISTS (SELECT 1 FROM core_roles r WHERE r.id = rp.role_id AND r.deleted_at IS NULL)
    OR NOT EXISTS (SELECT 1 FROM core_permissions p WHERE p.id = rp.permission_id AND p.deleted_at IS NULL)
  );

-- Clean orphaned role_menus
UPDATE core_role_menus rm
SET deleted_at = NOW()
WHERE rm.deleted_at IS NULL
  AND (
    NOT EXISTS (SELECT 1 FROM core_roles r WHERE r.id = rm.role_id AND r.deleted_at IS NULL)
    OR NOT EXISTS (SELECT 1 FROM core_menus m WHERE m.id = rm.menu_id AND m.deleted_at IS NULL)
  );

-- Clean orphaned role_apis
UPDATE core_role_apis ra
SET deleted_at = NOW()
WHERE ra.deleted_at IS NULL
  AND (
    NOT EXISTS (SELECT 1 FROM core_roles r WHERE r.id = ra.role_id AND r.deleted_at IS NULL)
    OR NOT EXISTS (SELECT 1 FROM core_apis a WHERE a.id = ra.api_id AND a.deleted_at IS NULL)
  );

-- Clean orphaned menu_buttons
UPDATE core_menu_buttons mb
SET deleted_at = NOW()
WHERE mb.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM core_menus m WHERE m.id = mb.menu_id AND m.deleted_at IS NULL);
```

---

## 定时任务建议

### 1. 每日数据完整性检查

```go
// DailyIntegrityCheck - Run daily integrity check
func DailyIntegrityCheck() {
    log.Info("Starting daily integrity check...")
    
    // Check orphaned records
    orphanedUserRoles := checkOrphanedUserRoles()
    orphanedRolePermissions := checkOrphanedRolePermissions()
    orphanedRoleMenus := checkOrphanedRoleMenus()
    orphanedRoleAPIs := checkOrphanedRoleAPIs()
    orphanedMenuButtons := checkOrphanedMenuButtons()
    
    // Report findings
    if orphanedUserRoles > 0 || orphanedRolePermissions > 0 || 
       orphanedRoleMenus > 0 || orphanedRoleAPIs > 0 || orphanedMenuButtons > 0 {
        log.Warnf("Found orphaned records: user_roles=%d, role_permissions=%d, "+
            "role_menus=%d, role_apis=%d, menu_buttons=%d",
            orphanedUserRoles, orphanedRolePermissions, 
            orphanedRoleMenus, orphanedRoleAPIs, orphanedMenuButtons)
        
        // Send alert notification
        SendAlertNotification("Data Integrity Issue Detected", 
            fmt.Sprintf("Found %d orphaned records", 
                orphanedUserRoles + orphanedRolePermissions + 
                orphanedRoleMenus + orphanedRoleAPIs + orphanedMenuButtons))
    }
    
    log.Info("Daily integrity check completed")
}
```

### 2. 每周自动清理孤立数据

```go
// WeeklyCleanup - Run weekly cleanup of orphaned data
func WeeklyCleanup() {
    log.Info("Starting weekly cleanup...")
    
    db.Transaction(func(tx *gorm.DB) error {
        // Clean orphaned user_roles
        if err := cleanOrphanedUserRoles(tx); err != nil {
            return err
        }
        
        // Clean orphaned role_permissions
        if err := cleanOrphanedRolePermissions(tx); err != nil {
            return err
        }
        
        // Clean orphaned role_menus
        if err := cleanOrphanedRoleMenus(tx); err != nil {
            return err
        }
        
        // Clean orphaned role_apis
        if err := cleanOrphanedRoleAPIs(tx); err != nil {
            return err
        }
        
        // Clean orphaned menu_buttons
        if err := cleanOrphanedMenuButtons(tx); err != nil {
            return err
        }
        
        log.Info("Weekly cleanup completed")
        return nil
    })
}
```

---

## 缓存一致性维护

### 1. 权限变更时清除缓存

```go
// InvalidatePermissionCache - Clear permission cache when permissions change
func InvalidatePermissionCache(roleID int) {
    // Clear role permission cache
    cache.Delete(fmt.Sprintf("role:permissions:%d", roleID))
    
    // Clear all users with this role
    var userIDs []int
    db.Model(&UserRole{}).
        Where("role_id = ? AND deleted_at IS NULL", roleID).
        Pluck("user_id", &userIDs)
    
    for _, userID := range userIDs {
        cache.Delete(fmt.Sprintf("user:permissions:%d", userID))
        cache.Delete(fmt.Sprintf("user:menus:%d", userID))
    }
    
    // Reload Casbin policies
    enforcer.LoadPolicy()
}
```

### 2. 用户角色变更时清除缓存

```go
// InvalidateUserCache - Clear user cache when user roles change
func InvalidateUserCache(userID int) {
    cache.Delete(fmt.Sprintf("user:permissions:%d", userID))
    cache.Delete(fmt.Sprintf("user:menus:%d", userID))
    cache.Delete(fmt.Sprintf("user:roles:%d", userID))
    
    // Reload user's Casbin policies
    enforcer.LoadPolicy()
}
```

---

## 最佳实践总结

### ✅ DO (推荐做法)

1. **使用事务**: 所有涉及多表的操作都使用事务
2. **软删除优先**: 核心业务数据优先使用软删除
3. **删除前检查**: 删除前检查关联数据，避免产生孤立数据
4. **记录操作日志**: 所有重要操作都记录审计日志
5. **清除缓存**: 数据变更后及时清除相关缓存
6. **定期检查**: 定期运行数据完整性检查脚本
7. **错误处理**: 完善的错误处理和回滚机制

### ❌ DON'T (避免做法)

1. **直接物理删除**: 避免直接DELETE核心业务数据
2. **跳过检查**: 不要跳过关联数据检查
3. **忽略事务**: 不要在多表操作时忽略事务
4. **忘记清缓存**: 数据变更后不清除缓存会导致数据不一致
5. **批量操作不验证**: 批量操作前不验证数据有效性
6. **忽略错误**: 不要忽略数据库操作错误

---

## 监控和告警

### 关键指标

1. **孤立数据数量**: 定期检查孤立数据的数量
2. **删除操作失败率**: 监控删除操作的失败率
3. **事务回滚率**: 监控事务回滚的频率
4. **缓存不一致**: 监控缓存与数据库的不一致情况

### 告警规则

```yaml
alerts:
  - name: OrphanedDataDetected
    condition: orphaned_records > 100
    severity: warning
    action: send_notification
    
  - name: HighDeleteFailureRate
    condition: delete_failure_rate > 5%
    severity: critical
    action: send_alert
    
  - name: TransactionRollbackSpike
    condition: rollback_rate > 10%
    severity: warning
    action: investigate
```

---

## 总结

虽然没有数据库级别的外键约束，但通过严格的应用层控制和定期的数据完整性检查，可以有效保证数据的一致性和完整性。关键是要：

1. 在代码中严格执行数据完整性检查
2. 使用事务保证操作的原子性
3. 优先使用软删除
4. 定期运行数据完整性检查和清理脚本
5. 完善的监控和告警机制

这样既能享受无外键设计带来的性能优势，又能保证数据的完整性和一致性。

