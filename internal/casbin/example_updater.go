package casbin

/*
完整的权限立即更新示例

// ============================================
// 示例 1: 在 Service 层使用立即更新
// ============================================

package service

import (
	"context"
	"beans/admin/internal/dao"
	"beans/admin/internal/logger"
	"beans/admin/internal/middleware"
)

// AssignAPIsToRole 分配 API 权限给角色
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
	log := logger.FromContext(ctx)

	// 1. 更新数据库
	err := dao.AssignAPIsToRole(dao.Db.GetDB(), roleID, apiIDs)
	if err != nil {
		return err
	}

	// 2. 获取角色信息
	role, err := dao.GetRoleWithID(dao.Db.GetDB(), roleID)
	if err != nil {
		return err
	}

	// 3. 立即同步更新（阻塞式，确保立即生效）
	updater := middleware.GetCasbinUpdater()
	if updater != nil {
		err = updater.ImmediateUpdateRolePolicy(roleID, role.Name)
		if err != nil {
			log.Errorf("Failed to update role policy immediately: %v", err)
			// 可以选择返回错误或继续（后台会定期同步）
		} else {
			log.Infof("Role policy updated immediately: role=%s", role.Name)
		}
	}

	return nil
}

// AssignRolesToUser 分配角色给用户
func (s *userService) AssignRolesToUser(ctx context.Context, userID int, roleIDs []int) error {
	log := logger.FromContext(ctx)

	// 1. 更新数据库
	err := dao.AssignRolesToUser(dao.Db.GetDB(), userID, roleIDs)
	if err != nil {
		return err
	}

	// 2. 获取用户信息
	user, err := dao.GetUserWithID(dao.Db.GetDB(), userID)
	if err != nil {
		return err
	}

	// 3. 立即同步更新
	updater := middleware.GetCasbinUpdater()
	if updater != nil {
		err = updater.ImmediateUpdateUserRole(userID, user.Username)
		if err != nil {
			log.Errorf("Failed to update user role immediately: %v", err)
		} else {
			log.Infof("User role updated immediately: user=%s", user.Username)
		}
	}

	return nil
}

// DeleteRole 删除角色
func (s *roleService) DeleteRole(ctx context.Context, roleID int) error {
	log := logger.FromContext(ctx)

	// 1. 检查前置条件
	// ... (检查是否有子角色、是否有用户等)

	// 2. 获取角色信息（删除前）
	role, err := dao.GetRoleWithID(dao.Db.GetDB(), roleID)
	if err != nil {
		return err
	}

	// 3. 删除数据库记录
	err = dao.DeleteRole(dao.Db.GetDB(), roleID)
	if err != nil {
		return err
	}

	// 4. 立即从 Casbin 删除
	updater := middleware.GetCasbinUpdater()
	if updater != nil {
		err = updater.ImmediateDeleteRole(role.Name)
		if err != nil {
			log.Errorf("Failed to delete role from Casbin: %v", err)
		} else {
			log.Infof("Role deleted from Casbin: role=%s", role.Name)
		}
	}

	return nil
}

// ============================================
// 示例 2: 异步更新（高并发场景）
// ============================================

// AssignAPIsToRoleAsync 异步分配 API 权限
func (s *roleService) AssignAPIsToRoleAsync(ctx context.Context, roleID int, apiIDs []int) error {
	log := logger.FromContext(ctx)

	// 1. 更新数据库
	err := dao.AssignAPIsToRole(dao.Db.GetDB(), roleID, apiIDs)
	if err != nil {
		return err
	}

	// 2. 异步更新（非阻塞）
	role, _ := dao.GetRoleWithID(dao.Db.GetDB(), roleID)
	updater := middleware.GetCasbinUpdater()
	if updater != nil {
		// 发送到 channel，立即返回
		err = updater.UpdateRolePolicy(roleID, role.Name)
		if err != nil {
			log.Errorf("Failed to send update event: %v", err)
		}
	}

	// 3. 立即返回，不等待更新完成
	return nil
}

// ============================================
// 示例 3: 批量操作优化
// ============================================

// BatchAssignRoles 批量分配角色
func (s *userService) BatchAssignRoles(ctx context.Context, assignments []UserRoleAssignment) error {
	log := logger.FromContext(ctx)

	// 1. 批量更新数据库
	for _, assignment := range assignments {
		err := dao.AssignRolesToUser(dao.Db.GetDB(), assignment.UserID, assignment.RoleIDs)
		if err != nil {
			log.Errorf("Failed to assign roles to user %d: %v", assignment.UserID, err)
			continue
		}
	}

	// 2. 触发一次全量同步（而不是每个用户都同步）
	updater := middleware.GetCasbinUpdater()
	if updater != nil {
		err := updater.TriggerFullSync()
		if err != nil {
			log.Errorf("Failed to trigger full sync: %v", err)
		} else {
			log.Info("Full sync triggered after batch assignment")
		}
	}

	return nil
}

// ============================================
// 示例 4: 使用 MQ 发布更新事件
// ============================================

// AssignAPIsToRoleWithMQ 通过 MQ 发布更新事件
func (s *roleService) AssignAPIsToRoleWithMQ(ctx context.Context, roleID int, apiIDs []int) error {
	log := logger.FromContext(ctx)

	// 1. 更新数据库
	err := dao.AssignAPIsToRole(dao.Db.GetDB(), roleID, apiIDs)
	if err != nil {
		return err
	}

	// 2. 发布 MQ 消息
	role, _ := dao.GetRoleWithID(dao.Db.GetDB(), roleID)

	// 假设有全局 MQ producer
	// mqProducer := mq_client.GetProducer()
	// casbinProducer := casbin.NewMQProducer(mqProducer, casbin.DefaultMQProducerConfig())
	//
	// err = casbinProducer.PublishRolePolicyUpdate(roleID, role.Name)
	// if err != nil {
	// 	log.Errorf("Failed to publish update event: %v", err)
	// }

	log.Infof("Update event published for role: %s", role.Name)
	return nil
}

// ============================================
// 示例 5: 错误处理策略
// ============================================

// AssignAPIsToRoleWithRetry 带重试的权限分配
func (s *roleService) AssignAPIsToRoleWithRetry(ctx context.Context, roleID int, apiIDs []int) error {
	log := logger.FromContext(ctx)

	// 1. 更新数据库
	err := dao.AssignAPIsToRole(dao.Db.GetDB(), roleID, apiIDs)
	if err != nil {
		return err
	}

	// 2. 尝试立即更新，失败则异步重试
	role, _ := dao.GetRoleWithID(dao.Db.GetDB(), roleID)
	updater := middleware.GetCasbinUpdater()

	if updater != nil {
		// 尝试立即更新
		err = updater.ImmediateUpdateRolePolicy(roleID, role.Name)
		if err != nil {
			log.Errorf("Immediate update failed: %v, falling back to async", err)

			// 失败则发送到异步队列
			err = updater.UpdateRolePolicy(roleID, role.Name)
			if err != nil {
				log.Errorf("Async update also failed: %v", err)
				// 依赖定期同步作为最后保底
			}
		}
	}

	return nil
}

// ============================================
// 示例 6: 监控和调试
// ============================================

// GetCasbinUpdateStatus 获取 Casbin 更新状态
func GetCasbinUpdateStatus() map[string]interface{} {
	updater := middleware.GetCasbinUpdater()
	if updater == nil {
		return map[string]interface{}{
			"status": "not_initialized",
		}
	}

	return map[string]interface{}{
		"status":        "running",
		"is_running":    updater.IsRunning(),
		"channel_len":   updater.GetChannelLen(),
		"channel_cap":   updater.GetChannelCap(),
		"channel_usage": float64(updater.GetChannelLen()) / float64(updater.GetChannelCap()) * 100,
	}
}

// ============================================
// 示例 7: 测试辅助函数
// ============================================

// WaitForPermissionUpdate 等待权限更新完成（测试用）
func WaitForPermissionUpdate(updater *Updater, timeout time.Duration) error {
	start := time.Now()
	for {
		if updater.GetChannelLen() == 0 {
			return nil
		}

		if time.Since(start) > timeout {
			return fmt.Errorf("timeout waiting for permission update")
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// ============================================
// 示例 8: 自定义更新事件
// ============================================

// SendCustomUpdateEvent 发送自定义更新事件
func SendCustomUpdateEvent(updater *Updater, eventType UpdateType, data map[string]interface{}) error {
	event := &UpdateEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	}

	return updater.SendEvent(event)
}

// ============================================
// 数据结构定义
// ============================================

type UserRoleAssignment struct {
	UserID  int
	RoleIDs []int
}

*/
