# Casbin 权限立即更新 - 快速参考

## 🚀 快速开始

### 1. 初始化（在 main.go 中）

```go
// 创建 Updater
updaterConfig := casbin.DefaultUpdaterConfig()
casbinUpdater = casbin.NewUpdater(casbinManager, updaterConfig)
casbinUpdater.Start(3) // 启动 3 个 worker

// 注册到 middleware
middleware.InitCasbinUpdater(casbinUpdater)

// 应用关闭时停止
defer casbinUpdater.Stop()
```

### 2. 在 Service 中使用

```go
// 获取 updater
updater := middleware.GetCasbinUpdater()

// 立即更新（阻塞）
updater.ImmediateUpdateRolePolicy(roleID, roleName)

// 异步更新（非阻塞）
updater.UpdateRolePolicy(roleID, roleName)
```

## 📋 API 速查表

### 同步方法（阻塞式）

| 方法 | 用途 | 示例 |
|------|------|------|
| `ImmediateUpdateRolePolicy(roleID, roleName)` | 更新角色 API 权限 | 分配 API 给角色后 |
| `ImmediateUpdateUserRole(userID, username)` | 更新用户角色 | 分配角色给用户后 |
| `ImmediateDeleteRole(roleName)` | 删除角色 | 删除角色后 |
| `ImmediateDeleteUser(username)` | 删除用户 | 删除用户后 |
| `ImmediateFullSync()` | 全量同步 | 批量操作后 |

### 异步方法（非阻塞）

| 方法 | 用途 | 示例 |
|------|------|------|
| `UpdateRolePolicy(roleID, roleName)` | 异步更新角色权限 | 高并发场景 |
| `UpdateUserRole(userID, username)` | 异步更新用户角色 | 高并发场景 |
| `DeleteRole(roleName)` | 异步删除角色 | 非关键操作 |
| `DeleteUser(username)` | 异步删除用户 | 非关键操作 |
| `TriggerFullSync()` | 异步全量同步 | 批量操作 |

### 监控方法

| 方法 | 返回值 | 说明 |
|------|--------|------|
| `IsRunning()` | `bool` | 是否运行中 |
| `GetChannelLen()` | `int` | 待处理事件数 |
| `GetChannelCap()` | `int` | Channel 容量 |

## 🎯 使用场景

### 场景 1: 分配 API 权限（关键操作）

```go
func AssignAPIsToRole(roleID int, apiIDs []int) error {
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    role, _ := dao.GetRoleWithID(db, roleID)
    updater := middleware.GetCasbinUpdater()
    
    // 立即更新，确保立即生效
    return updater.ImmediateUpdateRolePolicy(roleID, role.Name)
}
```

### 场景 2: 分配角色（高并发）

```go
func AssignRolesToUser(userID int, roleIDs []int) error {
    dao.AssignRolesToUser(db, userID, roleIDs)
    
    user, _ := dao.GetUserWithID(db, userID)
    updater := middleware.GetCasbinUpdater()
    
    // 异步更新，快速返回
    updater.UpdateUserRole(userID, user.Username)
    return nil
}
```

### 场景 3: 删除角色

```go
func DeleteRole(roleID int) error {
    role, _ := dao.GetRoleWithID(db, roleID)
    dao.DeleteRole(db, roleID)
    
    updater := middleware.GetCasbinUpdater()
    
    // 立即删除
    return updater.ImmediateDeleteRole(role.Name)
}
```

### 场景 4: 批量操作

```go
func BatchAssignRoles(assignments []Assignment) error {
    // 批量更新数据库
    for _, a := range assignments {
        dao.AssignRolesToUser(db, a.UserID, a.RoleIDs)
    }
    
    // 触发一次全量同步
    updater := middleware.GetCasbinUpdater()
    return updater.TriggerFullSync()
}
```

## ⚖️ 选择建议

| 场景 | 推荐方法 | 原因 |
|------|---------|------|
| 🔐 关键权限操作 | `Immediate*` | 确保立即生效 |
| 🚀 高并发场景 | 异步方法 | 不阻塞业务 |
| 📦 批量操作 | `TriggerFullSync()` | 减少同步次数 |
| 🔧 开发测试 | `Immediate*` | 便于调试 |
| 🏭 生产环境 | 异步方法 + 定期同步 | 性能最优 |

## 🛡️ 错误处理

### 严格模式（推荐关键操作）

```go
if err := updater.ImmediateUpdateRolePolicy(roleID, roleName); err != nil {
    return fmt.Errorf("failed to update permission: %w", err)
}
```

### 宽松模式（推荐一般操作）

```go
if err := updater.ImmediateUpdateRolePolicy(roleID, roleName); err != nil {
    log.Errorf("Failed to update permission: %v", err)
    // 继续执行，定期同步会保底
}
```

### 降级模式（推荐高并发）

```go
if err := updater.ImmediateUpdateRolePolicy(roleID, roleName); err != nil {
    log.Warn("Immediate update failed, falling back to async")
    updater.UpdateRolePolicy(roleID, roleName) // 降级为异步
}
```

## 📊 监控示例

```go
func MonitorUpdater() {
    updater := middleware.GetCasbinUpdater()
    
    if !updater.IsRunning() {
        log.Error("Updater not running!")
        return
    }
    
    channelLen := updater.GetChannelLen()
    channelCap := updater.GetChannelCap()
    usage := float64(channelLen) / float64(channelCap) * 100
    
    log.Infof("Updater status: usage=%.2f%%, pending=%d", usage, channelLen)
    
    if usage > 80 {
        log.Warnf("Channel is %.2f%% full!", usage)
    }
}
```

## ⚙️ 配置调优

### 默认配置（适合大多数场景）

```go
casbin.DefaultUpdaterConfig()
// ChannelSize: 1000
// BatchSize: 10
// BatchTimeout: 100ms
// WorkerCount: 3
```

### 高并发配置

```go
casbin.UpdaterConfig{
    ChannelSize:  5000,
    BatchSize:    50,
    BatchTimeout: 50 * time.Millisecond,
    WorkerCount:  10,
}
```

### 低延迟配置

```go
casbin.UpdaterConfig{
    ChannelSize:  500,
    BatchSize:    5,
    BatchTimeout: 10 * time.Millisecond,
    WorkerCount:  5,
}
```

## 🔄 与定期同步配合

```go
// 立即更新 + 定期同步（双保险）
updater.UpdateRolePolicy(roleID, roleName)  // 立即触发

// 定期同步作为保底（每 5 分钟）
syncer := casbin.NewSyncer(manager, casbin.DefaultSyncConfig())
syncer.Start()
```

## 🚨 常见问题

### Q1: 立即更新失败怎么办？
**A**: 依赖定期同步作为保底，或使用降级模式。

### Q2: 如何知道更新是否完成？
**A**: 立即更新会阻塞直到完成，异步更新可通过 `GetChannelLen()` 监控。

### Q3: Channel 满了怎么办？
**A**: 增加 `ChannelSize` 或增加 `WorkerCount`。

### Q4: 性能影响大吗？
**A**: 异步更新对性能影响很小，立即更新会有一定延迟。

### Q5: 需要手动调用 SavePolicy 吗？
**A**: 不需要，Updater 内部会自动处理。

## 📚 更多资源

- 详细使用指南: `UPDATER_USAGE.md`
- 代码示例: `example_updater.go`
- 完整文档: `README.md`
- 更新日志: `CHANGELOG.md`

## 💡 最佳实践

1. ✅ **关键操作使用立即更新**
2. ✅ **高并发使用异步更新**
3. ✅ **批量操作使用全量同步**
4. ✅ **添加监控和告警**
5. ✅ **定期同步作为保底**
6. ✅ **适当的错误处理**
7. ✅ **充分的日志记录**

---

**提示**: 这只是快速参考，详细信息请查看 `UPDATER_USAGE.md`

