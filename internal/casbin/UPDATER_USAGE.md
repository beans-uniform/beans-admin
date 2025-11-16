# Casbin 权限立即更新使用指南

## 概述

提供三种权限更新方式：
1. **立即同步更新** - 阻塞式，适合关键操作
2. **异步 Channel 更新** - 非阻塞，适合高并发场景
3. **MQ 消息队列更新** - 分布式，适合微服务架构

## 1. 立即同步更新（推荐用于关键操作）

### 初始化

```go
// main.go
enforcer, _ := casbin.Init(dao.Db, "./rbac_model.conf")
casbinManager := casbin.NewManager(enforcer, dao.Db.GetDB())

// 创建 Updater
updaterConfig := casbin.DefaultUpdaterConfig()
casbinUpdater := casbin.NewUpdater(casbinManager, updaterConfig)

// 启动 worker
casbinUpdater.Start(3) // 3 个 worker 协程
defer casbinUpdater.Stop()

// 设置为全局变量
middleware.InitCasbinUpdater(casbinUpdater)
```

### 使用场景 A: 分配 API 权限给角色

```go
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    log := logger.FromContext(ctx)
    
    // 1. 更新数据库
    err := dao.AssignAPIsToRole(db, roleID, apiIDs)
    if err != nil {
        return err
    }
    
    // 2. 获取角色信息
    role, err := dao.GetRoleWithID(db, roleID)
    if err != nil {
        return err
    }
    
    // 3. 立即同步更新（阻塞，确保立即生效）
    err = middleware.GlobalCasbinUpdater.ImmediateUpdateRolePolicy(roleID, role.Name)
    if err != nil {
        log.Errorf("Failed to update role policy immediately: %v", err)
        // 可以选择返回错误或继续（后台会定期同步）
    }
    
    log.Infof("Role API permissions updated: role_id=%d", roleID)
    return nil
}
```

### 使用场景 B: 分配角色给用户

```go
func (s *userService) AssignRolesToUser(ctx context.Context, userID int, roleIDs []int) error {
    log := logger.FromContext(ctx)
    
    // 1. 更新数据库
    err := dao.AssignRolesToUser(db, userID, roleIDs)
    if err != nil {
        return err
    }
    
    // 2. 获取用户信息
    user, err := dao.GetUserWithID(db, userID)
    if err != nil {
        return err
    }
    
    // 3. 立即同步更新
    err = middleware.GlobalCasbinUpdater.ImmediateUpdateUserRole(userID, user.Username)
    if err != nil {
        log.Errorf("Failed to update user role immediately: %v", err)
    }
    
    log.Infof("User roles updated: user_id=%d", userID)
    return nil
}
```

### 使用场景 C: 删除角色

```go
func (s *roleService) DeleteRole(ctx context.Context, roleID int) error {
    log := logger.FromContext(ctx)
    
    // 1. 获取角色信息（删除前）
    role, err := dao.GetRoleWithID(db, roleID)
    if err != nil {
        return err
    }
    
    // 2. 删除数据库记录
    err = dao.DeleteRole(db, roleID)
    if err != nil {
        return err
    }
    
    // 3. 立即从 Casbin 删除
    err = middleware.GlobalCasbinUpdater.ImmediateDeleteRole(role.Name)
    if err != nil {
        log.Errorf("Failed to delete role from Casbin: %v", err)
    }
    
    log.Infof("Role deleted: role_id=%d", roleID)
    return nil
}
```

## 2. 异步 Channel 更新（推荐用于高并发）

### 优势
- ✅ 非阻塞，不影响业务响应速度
- ✅ 自动批处理，提高性能
- ✅ 失败自动重试

### 使用方法

```go
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 1. 更新数据库
    err := dao.AssignAPIsToRole(db, roleID, apiIDs)
    if err != nil {
        return err
    }
    
    // 2. 异步更新（非阻塞）
    role, _ := dao.GetRoleWithID(db, roleID)
    err = middleware.GlobalCasbinUpdater.UpdateRolePolicy(roleID, role.Name)
    if err != nil {
        log.Errorf("Failed to send update event: %v", err)
        // 不影响主流程，后台会定期同步
    }
    
    return nil
}
```

### 监控 Channel 状态

```go
// 检查 channel 使用情况
channelLen := updater.GetChannelLen()    // 当前待处理事件数
channelCap := updater.GetChannelCap()    // channel 容量

if channelLen > channelCap*0.8 {
    log.Warnf("Casbin update channel is %d%% full", channelLen*100/channelCap)
}
```

## 3. MQ 消息队列更新（推荐用于微服务）

### 架构

```
Service A (修改权限)          Service B (Casbin 服务)
     │                              │
     ├─ 更新数据库                  │
     │                              │
     ├─ 发送 MQ 消息 ──────────────>│
     │                              │
     │                         ├─ 消费消息
     │                         │
     │                         ├─ 更新 Casbin
     │                         │
     └─ 返回成功                └─ 完成
```

### 初始化 MQ Consumer

```go
// main.go
func appSetup() (*http.Server, error) {
    // ... 其他初始化 ...
    
    // 创建 Casbin Updater
    updaterConfig := casbin.DefaultUpdaterConfig()
    casbinUpdater := casbin.NewUpdater(casbinManager, updaterConfig)
    casbinUpdater.Start(3)
    
    // 创建 MQ Consumer
    mqConsumer := mq_client.GetConsumer() // 假设已有 MQ consumer
    casbinMQConsumer := casbin.NewMQConsumer(casbinUpdater, mqConsumer)
    
    // 启动消费
    mqConfig := casbin.DefaultMQConsumerConfig()
    if err := casbinMQConsumer.Start(mqConfig); err != nil {
        return nil, err
    }
    
    // 保存到全局变量
    middleware.InitCasbinMQConsumer(casbinMQConsumer)
    
    return srv, nil
}
```

### 发布更新事件

```go
// 在 Service A 中发布更新事件
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 1. 更新数据库
    err := dao.AssignAPIsToRole(db, roleID, apiIDs)
    if err != nil {
        return err
    }
    
    // 2. 发布 MQ 消息
    role, _ := dao.GetRoleWithID(db, roleID)
    mqProducer := mq_client.GetProducer()
    casbinProducer := casbin.NewMQProducer(mqProducer, casbin.DefaultMQProducerConfig())
    
    err = casbinProducer.PublishRolePolicyUpdate(roleID, role.Name)
    if err != nil {
        log.Errorf("Failed to publish update event: %v", err)
        // 不影响主流程
    }
    
    return nil
}
```

### MQ 消息格式

```json
{
  "type": "role_policy",
  "timestamp": "2025-01-01T12:00:00Z",
  "data": {
    "role_id": 1,
    "role_name": "admin"
  }
}
```

## 4. 三种方式对比

| 特性 | 立即同步 | 异步 Channel | MQ 消息队列 |
|------|---------|-------------|------------|
| **响应速度** | 慢（阻塞） | 快（非阻塞） | 快（非阻塞） |
| **可靠性** | 高 | 中 | 高 |
| **适用场景** | 关键操作 | 高并发 | 微服务 |
| **复杂度** | 低 | 低 | 高 |
| **分布式支持** | ❌ | ❌ | ✅ |
| **失败处理** | 立即返回错误 | 后台重试 | MQ 重试机制 |

## 5. 最佳实践

### 方案 A: 单体应用（推荐）

```go
// 使用立即同步 + 定期同步
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 更新数据库
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    // 立即同步（确保立即生效）
    role, _ := dao.GetRoleWithID(db, roleID)
    updater.ImmediateUpdateRolePolicy(roleID, role.Name)
    
    return nil
}

// 同时启动定期同步作为保底
syncer := casbin.NewSyncer(manager, casbin.DefaultSyncConfig())
syncer.Start()
```

### 方案 B: 高并发应用

```go
// 使用异步 Channel + 定期同步
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 更新数据库
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    // 异步更新（不阻塞）
    role, _ := dao.GetRoleWithID(db, roleID)
    updater.UpdateRolePolicy(roleID, role.Name)
    
    return nil
}

// 启动多个 worker 处理
updater.Start(5) // 5 个 worker
```

### 方案 C: 微服务架构

```go
// Service A: 发布 MQ 消息
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    role, _ := dao.GetRoleWithID(db, roleID)
    mqProducer.PublishRolePolicyUpdate(roleID, role.Name)
    
    return nil
}

// Service B: 消费 MQ 消息并更新 Casbin
// (自动处理，无需额外代码)
```

## 6. 错误处理

### 处理更新失败

```go
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 更新数据库
    if err := dao.AssignAPIsToRole(db, roleID, apiIDs); err != nil {
        return err
    }
    
    // 尝试立即更新
    role, _ := dao.GetRoleWithID(db, roleID)
    if err := updater.ImmediateUpdateRolePolicy(roleID, role.Name); err != nil {
        log.Errorf("Failed to update Casbin immediately: %v", err)
        
        // 选项 1: 返回错误（严格模式）
        // return fmt.Errorf("failed to update permissions: %w", err)
        
        // 选项 2: 记录日志但继续（宽松模式，依赖定期同步）
        log.Warn("Permission update failed, will retry in background sync")
    }
    
    return nil
}
```

## 7. 监控和调试

### 添加监控指标

```go
// 监控 updater 状态
func MonitorCasbinUpdater(updater *casbin.Updater) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        if !updater.IsRunning() {
            log.Error("Casbin updater is not running!")
            // 发送告警
        }
        
        channelLen := updater.GetChannelLen()
        channelCap := updater.GetChannelCap()
        usage := float64(channelLen) / float64(channelCap) * 100
        
        log.Infof("Casbin updater status: channel_usage=%.2f%%, pending=%d",
            usage, channelLen)
        
        if usage > 80 {
            log.Warnf("Casbin update channel is %.2f%% full!", usage)
        }
    }
}
```

### 调试模式

```go
// 开发环境：使用立即同步 + 详细日志
if config.Env == "development" {
    updater.ImmediateUpdateRolePolicy(roleID, roleName)
    log.Infof("Role policy updated immediately: role=%s", roleName)
}

// 生产环境：使用异步更新
if config.Env == "production" {
    updater.UpdateRolePolicy(roleID, roleName)
}
```

## 8. 性能优化

### 批量更新

```go
// 批量分配角色时，只在最后触发一次全量同步
func (s *userService) BatchAssignRoles(ctx context.Context, assignments []RoleAssignment) error {
    // 1. 批量更新数据库
    for _, assignment := range assignments {
        dao.AssignRolesToUser(db, assignment.UserID, assignment.RoleIDs)
    }
    
    // 2. 触发一次全量同步（而不是每个用户都同步）
    updater.TriggerFullSync()
    
    return nil
}
```

### 配置优化

```go
// 高并发场景配置
config := casbin.UpdaterConfig{
    ChannelSize:  5000,              // 更大的 channel
    BatchSize:    50,                // 更大的批处理
    BatchTimeout: 50 * time.Millisecond, // 更短的超时
    WorkerCount:  10,                // 更多 worker
}
```

## 9. 完整示例

见 `internal/casbin/example_updater.go`

