# Casbin RBAC 权限管理

## 概述

完整的 Casbin RBAC 权限管理实现，支持自动同步、中间件集成和数据库持久化。

## 核心组件

### 1. Manager - 权限管理器
封装 Casbin enforcer，提供统一的权限管理接口。

### 2. Syncer - 自动同步器
后台协程定期从数据库同步权限策略。

### 3. Middleware - Gin 中间件
自动检查请求权限。

## 快速开始

### 1. 初始化 Casbin

```go
// main.go
func appSetup() (*http.Server, error) {
    // ... 其他初始化 ...

    // 初始化 Casbin enforcer
    enforcer, err := casbin.Init(dao.Db, "./rbac_model.conf")
    if err != nil {
        return nil, err
    }

    // 创建 Casbin Manager
    casbinManager := casbin.NewManager(enforcer, dao.Db.GetDB())

    // 初始化中间件
    middleware.InitCasbinManager(casbinManager)

    // 启动自动同步（可选）
    syncConfig := casbin.DefaultSyncConfig() // 或 QuickSyncConfig() 用于开发
    syncer := casbin.NewSyncer(casbinManager, syncConfig)
    syncer.Start()
    defer syncer.Stop() // 在 appShutdown 中调用

    // ... 启动服务器 ...
}
```

### 2. 在路由中使用中间件

```go
// internal/router/router.go
func NewRouter() *gin.Engine {
    r := gin.New()

    // 公开路由（不需要权限）
    public := r.Group("/api/v1")
    {
        public.POST("/auth/login", authAPI.Login)
    }

    // 需要认证的路由
    authenticated := r.Group("/api/v1")
    authenticated.Use(middleware.JWTAuthenticationMiddleware())
    {
        // 需要权限检查的路由
        protected := authenticated.Group("")
        protected.Use(middleware.CasbinMiddleware())
        {
            protected.GET("/users", userAPI.GetUsers)
            protected.POST("/users", userAPI.CreateUser)
            protected.PUT("/users/:id", userAPI.UpdateUser)
            protected.DELETE("/users/:id", userAPI.DeleteUser)
        }
    }

    return r
}
```

## 同步配置

### 预设配置

```go
// 默认配置：每 5 分钟同步一次
config := casbin.DefaultSyncConfig()

// 快速配置：每 30 秒同步一次（开发环境）
config := casbin.QuickSyncConfig()

// 禁用自动同步
config := casbin.DisabledSyncConfig()

// 自定义配置
config := casbin.SyncConfig{
    Enabled:       true,
    Interval:      10 * time.Minute,
    SyncOnStartup: true,
}
```

### 手动触发同步

```go
// 在角色权限变更后手动触发同步
syncer.TriggerSync()

// 或直接同步特定角色
casbinManager.SyncRolePolicies(roleID, roleName)
casbinManager.SyncUserRoles(userID, username)
```

## 使用场景

### 场景 1: 分配 API 权限给角色

```go
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 1. 更新数据库
    err := dao.AssignAPIsToRole(db, roleID, apiIDs)
    if err != nil {
        return err
    }

    // 2. 同步到 Casbin
    role, _ := dao.GetRoleWithID(db, roleID)
    err = middleware.GlobalCasbinManager.SyncRolePolicies(roleID, role.Name)
    if err != nil {
        return err
    }

    return nil
}
```

### 场景 2: 分配角色给用户

```go
func (s *userService) AssignRolesToUser(ctx context.Context, userID int, roleIDs []int) error {
    // 1. 更新数据库
    err := dao.AssignRolesToUser(db, userID, roleIDs)
    if err != nil {
        return err
    }

    // 2. 同步到 Casbin
    user, _ := dao.GetUserWithID(db, userID)
    err = middleware.GlobalCasbinManager.SyncUserRoles(userID, user.Username)
    if err != nil {
        return err
    }

    return nil
}
```

### 场景 3: 检查权限

```go
// 在业务逻辑中检查权限
hasPermission, err := middleware.GlobalCasbinManager.CheckPermission(
    username, 
    "/api/v1/users/123", 
    "DELETE",
)
if !hasPermission {
    return errors.New("permission denied")
}
```

## 工作流程

### 权限检查流程

```
1. 请求到达 → JWT 中间件验证 Token
                ↓
2. 提取 username 并存入 gin.Context
                ↓
3. Casbin 中间件检查权限
   - 获取 username
   - 获取 path 和 method
   - 调用 enforcer.Enforce(username, path, method)
                ↓
4. 有权限 → 继续处理请求
   无权限 → 返回 403 Forbidden
```

### 数据同步流程

```
数据库表                    Casbin 策略
-----------                -----------
core_users                 
core_roles                 
core_user_roles     →      g, alice, admin
core_apis                  
core_role_apis      →      p, admin, /api/v1/users/*, GET
                           p, admin, /api/v1/users/*, POST
```

## 性能优化

### 1. 自动同步 vs 手动同步

**自动同步（推荐生产环境）:**
- ✅ 定期同步，保证数据一致性
- ✅ 减少手动调用
- ❌ 可能有延迟（最多 interval 时间）

**手动同步（推荐开发环境）:**
- ✅ 即时生效
- ✅ 精确控制
- ❌ 需要在每次变更后手动调用

### 2. 同步频率建议

- **生产环境**: 5-10 分钟
- **测试环境**: 1-2 分钟
- **开发环境**: 30 秒或手动触发

### 3. 缓存策略

Casbin 内部已经有缓存机制，不需要额外缓存。但可以考虑：

```go
// 在 Redis 中缓存用户权限列表
func GetUserPermissions(userID int) ([]Permission, error) {
    cacheKey := fmt.Sprintf("user:permissions:%d", userID)
    
    // 尝试从缓存获取
    if cached, found := redis.Get(cacheKey); found {
        return cached, nil
    }
    
    // 从数据库查询
    permissions := queryUserPermissions(userID)
    
    // 缓存 5 分钟
    redis.Set(cacheKey, permissions, 5*time.Minute)
    
    return permissions, nil
}
```

## 监控和调试

### 查看同步状态

```go
// 检查同步器是否运行
isRunning := syncer.IsRunning()

// 获取最后同步时间
lastSync := syncer.GetLastSyncTime()
fmt.Printf("Last sync: %s\n", lastSync.Format(time.RFC3339))
```

### 查看当前策略

```go
// 获取所有策略
policies := enforcer.GetPolicy()
for _, p := range policies {
    fmt.Printf("Policy: %v\n", p)
}

// 获取所有角色分配
groupings := enforcer.GetGroupingPolicy()
for _, g := range groupings {
    fmt.Printf("Grouping: %v\n", g)
}

// 获取用户的角色
roles := casbinManager.GetRolesForUser("alice")
fmt.Printf("Alice's roles: %v\n", roles)

// 获取角色的权限
permissions, _ := casbinManager.GetPermissionsForRole("admin")
fmt.Printf("Admin permissions: %v\n", permissions)
```

## 故障排查

### 问题 1: 权限检查总是失败

**检查清单:**
1. JWT 中间件是否正确设置了 `username`
2. Casbin 策略是否已同步
3. 用户是否有对应的角色
4. 角色是否有对应的 API 权限

```go
// 调试代码
username := c.GetString("username")
roles := casbinManager.GetRolesForUser(username)
log.Printf("User %s has roles: %v", username, roles)

for _, role := range roles {
    perms, _ := casbinManager.GetPermissionsForRole(role)
    log.Printf("Role %s has permissions: %v", role, perms)
}
```

### 问题 2: 权限变更不生效

**解决方案:**
1. 手动触发同步: `syncer.TriggerSync()`
2. 检查同步器是否运行: `syncer.IsRunning()`
3. 检查数据库表是否正确更新
4. 检查日志中的同步错误

### 问题 3: 性能问题

**优化方案:**
1. 增加同步间隔（减少同步频率）
2. 使用 Redis 缓存用户权限
3. 优化数据库查询（添加索引）
4. 考虑使用 Casbin 的 Watcher 机制

## 安全建议

1. **最小权限原则**: 只授予必要的权限
2. **定期审计**: 定期检查权限分配
3. **日志记录**: 记录所有权限检查失败的请求
4. **敏感操作**: 对敏感操作添加额外验证

## 权限立即更新

### 三种更新方式

#### 方式 1: 立即同步更新（推荐用于关键操作）

```go
// 在 service 中使用
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    // 1. 更新数据库
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    // 2. 立即同步更新（阻塞式）
    role, _ := dao.GetRoleWithID(db, roleID)
    updater := middleware.GetCasbinUpdater()
    err := updater.ImmediateUpdateRolePolicy(roleID, role.Name)
    
    return err
}
```

#### 方式 2: 异步 Channel 更新（推荐用于高并发）

```go
// 非阻塞，发送到 channel 后立即返回
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    role, _ := dao.GetRoleWithID(db, roleID)
    updater := middleware.GetCasbinUpdater()
    updater.UpdateRolePolicy(roleID, role.Name) // 非阻塞
    
    return nil
}
```

#### 方式 3: MQ 消息队列更新（推荐用于微服务）

```go
// 发布 MQ 消息，由专门的消费者处理
func (s *roleService) AssignAPIsToRole(ctx context.Context, roleID int, apiIDs []int) error {
    dao.AssignAPIsToRole(db, roleID, apiIDs)
    
    role, _ := dao.GetRoleWithID(db, roleID)
    mqProducer := casbin.NewMQProducer(producer, casbin.DefaultMQProducerConfig())
    mqProducer.PublishRolePolicyUpdate(roleID, role.Name)
    
    return nil
}
```

### 可用的立即更新方法

```go
// 同步方法（阻塞）
updater.ImmediateUpdateRolePolicy(roleID, roleName)
updater.ImmediateUpdateUserRole(userID, username)
updater.ImmediateDeleteRole(roleName)
updater.ImmediateDeleteUser(username)
updater.ImmediateFullSync()

// 异步方法（非阻塞）
updater.UpdateRolePolicy(roleID, roleName)
updater.UpdateUserRole(userID, username)
updater.DeleteRole(roleName)
updater.DeleteUser(username)
updater.TriggerFullSync()
```

### 使用场景对比

| 场景 | 推荐方式 | 原因 |
|------|---------|------|
| 分配关键权限 | 立即同步 | 确保立即生效 |
| 高并发操作 | 异步 Channel | 不阻塞业务 |
| 微服务架构 | MQ 消息队列 | 解耦服务 |
| 批量操作 | 触发全量同步 | 减少同步次数 |

详细使用指南见 `UPDATER_USAGE.md`

## API 参考

详见 `example.go` 和 `example_updater.go` 文件中的完整示例。

