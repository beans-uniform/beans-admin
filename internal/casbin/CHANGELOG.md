# Casbin 权限更新功能更新日志

## 2025-11-12 - 权限立即更新功能

### 新增功能

#### 1. Updater - 权限立即更新器 (`updater.go`)

提供三种权限更新方式：

**立即同步更新（阻塞式）:**
- `ImmediateUpdateRolePolicy(roleID, roleName)` - 立即更新角色的 API 权限
- `ImmediateUpdateUserRole(userID, username)` - 立即更新用户的角色
- `ImmediateDeleteRole(roleName)` - 立即删除角色
- `ImmediateDeleteUser(username)` - 立即删除用户
- `ImmediateFullSync()` - 立即全量同步

**异步 Channel 更新（非阻塞）:**
- `UpdateRolePolicy(roleID, roleName)` - 异步更新角色权限
- `UpdateUserRole(userID, username)` - 异步更新用户角色
- `DeleteRole(roleName)` - 异步删除角色
- `DeleteUser(username)` - 异步删除用户
- `TriggerFullSync()` - 异步触发全量同步

**特性:**
- ✅ 支持多 worker 并发处理
- ✅ 可配置 channel 大小和批处理参数
- ✅ 优雅启动和停止
- ✅ 完整的错误处理和日志记录
- ✅ 支持监控（channel 使用率等）

#### 2. MQ 集成 (`mq_consumer.go`)

**MQConsumer - 消息队列消费者:**
- 从 MQ 消费权限更新事件
- 自动处理消息确认和重试
- 支持自定义队列配置

**MQProducer - 消息队列生产者:**
- `PublishRolePolicyUpdate()` - 发布角色权限更新事件
- `PublishUserRoleUpdate()` - 发布用户角色更新事件
- `PublishDeleteRole()` - 发布删除角色事件
- `PublishDeleteUser()` - 发布删除用户事件
- `PublishFullSync()` - 发布全量同步事件

**特性:**
- ✅ 兼容现有 `internal/mq_client` 接口
- ✅ 支持自定义 Exchange 和 Routing Key
- ✅ JSON 格式消息序列化
- ✅ 完整的错误处理

#### 3. Middleware 增强 (`casbin_rbac_middleware.go`)

新增全局变量和初始化函数：
- `casbinUpdater` - 全局 Updater 实例
- `InitCasbinUpdater()` - 初始化 Updater
- `GetCasbinManager()` - 获取 Manager
- `GetCasbinUpdater()` - 获取 Updater

#### 4. Main 集成 (`main.go`)

在应用启动时：
```go
// 创建和启动 Updater
casbinUpdater = casbin.NewUpdater(casbinManager, updaterConfig)
casbinUpdater.Start(3) // 3 个 worker
middleware.InitCasbinUpdater(casbinUpdater)
```

在应用关闭时：
```go
// 优雅停止 Updater
casbinUpdater.Stop()
```

### 文档

#### 新增文档

1. **UPDATER_USAGE.md** - 详细使用指南
   - 8 个完整示例
   - 三种更新方式对比
   - 最佳实践
   - 错误处理策略
   - 性能优化建议
   - 监控和调试方法

2. **example_updater.go** - 代码示例
   - 立即同步更新示例
   - 异步更新示例
   - 批量操作优化
   - MQ 集成示例
   - 错误处理和重试
   - 监控和调试
   - 测试辅助函数

#### 更新文档

1. **README.md** - 添加权限立即更新章节
   - 三种更新方式说明
   - 使用场景对比表
   - 快速开始示例

### 使用示例

#### 示例 1: 分配 API 权限给角色（立即生效）

```go
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 1. 更新数据库
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    // 2. 立即更新 Casbin（阻塞，确保立即生效）
    role, _ := dao.GetRoleWithID(db, roleID)
    updater := middleware.GetCasbinUpdater()
    return updater.ImmediateUpdateRolePolicy(roleID, role.Name)
}
```

#### 示例 2: 分配角色给用户（异步）

```go
func (s *userService) AssignRolesToUser(ctx context.Context, userID int, roleIDs []int) error {
    // 1. 更新数据库
    dao.AssignRolesToUser(db, userID, roleIDs)
    
    // 2. 异步更新（非阻塞，快速返回）
    user, _ := dao.GetUserWithID(db, userID)
    updater := middleware.GetCasbinUpdater()
    updater.UpdateUserRole(userID, user.Username) // 非阻塞
    
    return nil
}
```

#### 示例 3: 删除角色

```go
func (s *roleService) DeleteRole(ctx context.Context, roleID int) error {
    // 1. 获取角色信息（删除前）
    role, _ := dao.GetRoleWithID(db, roleID)
    
    // 2. 删除数据库记录
    dao.DeleteRole(db, roleID)
    
    // 3. 立即从 Casbin 删除
    updater := middleware.GetCasbinUpdater()
    return updater.ImmediateDeleteRole(role.Name)
}
```

### 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                      Application Layer                       │
│  (Service: 分配权限、删除角色等业务操作)                      │
└────────────────────┬────────────────────────────────────────┘
                     │
                     ├─ 1. 更新数据库
                     │
                     ├─ 2. 触发权限更新
                     │
         ┌───────────┴──────────┬──────────────┬──────────────┐
         │                      │              │              │
         v                      v              v              v
┌────────────────┐    ┌─────────────┐  ┌──────────┐  ┌──────────┐
│ 立即同步更新    │    │ 异步 Channel │  │ MQ 发布  │  │ 定期同步  │
│ (阻塞)         │    │ (非阻塞)     │  │ (解耦)   │  │ (保底)    │
└────────┬───────┘    └──────┬──────┘  └────┬─────┘  └────┬─────┘
         │                   │              │             │
         v                   v              v             v
┌─────────────────────────────────────────────────────────────┐
│                      Casbin Manager                          │
│  (SyncRolePolicies, SyncUserRoles, DeleteRole, etc.)        │
└────────────────────┬────────────────────────────────────────┘
                     │
                     v
┌─────────────────────────────────────────────────────────────┐
│                    Casbin Enforcer                           │
│  (内存中的权限策略，用于快速权限检查)                          │
└─────────────────────────────────────────────────────────────┘
```

### 三种更新方式对比

| 特性 | 立即同步 | 异步 Channel | MQ 消息队列 |
|------|---------|-------------|------------|
| **响应速度** | 慢（阻塞） | 快（非阻塞） | 快（非阻塞） |
| **可靠性** | 高 | 中 | 高 |
| **适用场景** | 关键操作 | 高并发 | 微服务 |
| **复杂度** | 低 | 低 | 高 |
| **分布式支持** | ❌ | ❌ | ✅ |
| **失败处理** | 立即返回错误 | 后台重试 | MQ 重试机制 |
| **实时性** | 立即生效 | 秒级延迟 | 秒级延迟 |

### 配置选项

#### Updater 配置

```go
type UpdaterConfig struct {
    ChannelSize  int           // Channel 缓冲区大小，默认 1000
    BatchSize    int           // 批处理大小，默认 10
    BatchTimeout time.Duration // 批处理超时，默认 100ms
    WorkerCount  int           // Worker 数量，默认 3
}

// 预定义配置
casbin.DefaultUpdaterConfig()  // 生产环境配置
```

#### MQ Consumer 配置

```go
type MQConsumerConfig struct {
    QueueName    string // 队列名称
    ExchangeName string // Exchange 名称
    RoutingKey   string // Routing Key
    ConsumerTag  string // Consumer Tag
    AutoAck      bool   // 自动确认
}

casbin.DefaultMQConsumerConfig()
```

#### MQ Producer 配置

```go
type MQProducerConfig struct {
    ExchangeName string // Exchange 名称
    RoutingKey   string // Routing Key
    Mandatory    bool   // Mandatory 标志
    Immediate    bool   // Immediate 标志
}

casbin.DefaultMQProducerConfig()
```

### 监控指标

```go
// 获取 Updater 状态
updater.IsRunning()        // 是否运行中
updater.GetChannelLen()    // 当前待处理事件数
updater.GetChannelCap()    // Channel 容量

// 计算使用率
usage := float64(updater.GetChannelLen()) / float64(updater.GetChannelCap()) * 100

// 告警阈值建议
if usage > 80 {
    log.Warn("Casbin updater channel is over 80% full!")
}
```

### 性能优化建议

1. **Worker 数量**: 根据更新频率调整，建议 3-10 个
2. **Channel 大小**: 高并发场景建议 5000-10000
3. **批量操作**: 批量更新时使用 `TriggerFullSync()` 而不是逐个更新
4. **异步优先**: 非关键操作优先使用异步更新
5. **监控告警**: 监控 channel 使用率，及时调整配置

### 错误处理策略

#### 策略 1: 严格模式（关键操作）

```go
// 立即更新失败则返回错误
if err := updater.ImmediateUpdateRolePolicy(roleID, roleName); err != nil {
    return fmt.Errorf("failed to update permission: %w", err)
}
```

#### 策略 2: 宽松模式（一般操作）

```go
// 立即更新失败则记录日志，依赖定期同步
if err := updater.ImmediateUpdateRolePolicy(roleID, roleName); err != nil {
    log.Errorf("Failed to update permission: %v", err)
    // 继续执行，定期同步会保底
}
```

#### 策略 3: 降级模式（高并发）

```go
// 先尝试立即更新，失败则降级为异步
if err := updater.ImmediateUpdateRolePolicy(roleID, roleName); err != nil {
    log.Warn("Immediate update failed, falling back to async")
    updater.UpdateRolePolicy(roleID, roleName) // 异步重试
}
```

### 测试建议

1. **单元测试**: 测试各个更新方法的正确性
2. **集成测试**: 测试与数据库和 Casbin 的集成
3. **压力测试**: 测试高并发场景下的性能
4. **故障测试**: 测试数据库连接失败等异常情况

### 兼容性

- ✅ 向后兼容现有 Casbin 功能
- ✅ 不影响现有定期同步机制
- ✅ 可选功能，不使用不影响系统运行
- ✅ 兼容现有 MQ 客户端接口

### 未来计划

- [ ] 支持更多事件类型（菜单权限、数据权限等）
- [ ] 添加 Prometheus 监控指标导出
- [ ] 支持批量更新优化
- [ ] 添加更多预定义配置模板
- [ ] 支持更多 MQ 实现（Kafka、NSQ 等）

### 相关文件

- `internal/casbin/updater.go` - 核心更新器实现
- `internal/casbin/mq_consumer.go` - MQ 集成
- `internal/casbin/example_updater.go` - 代码示例
- `internal/casbin/UPDATER_USAGE.md` - 详细使用指南
- `internal/casbin/README.md` - 总体文档
- `internal/middleware/casbin_rbac_middleware.go` - Middleware 集成
- `main.go` - 应用集成

### 贡献者

- AI Assistant (2025-11-12)

---

**注意**: 这是一个重要的功能更新，建议在生产环境部署前充分测试。

