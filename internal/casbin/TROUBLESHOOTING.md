# Casbin 权限问题排查指南

## 问题：更新用户角色后，使用新角色的权限请求 API 时 Casbin 检查不通过

### 问题描述

当你通过 API 更新用户的角色后（例如给用户分配新的角色），即使：
1. ✅ 数据库已经更新
2. ✅ 调用了 `ImmediateUpdateUserRole()` 立即同步到 Casbin
3. ✅ Casbin 中已经有了新的角色映射

但是用户使用原来的 JWT Token 请求需要新角色权限的 API 时，**仍然被拒绝访问**。

### 根本原因

这**不是 Casbin 的问题**，而是 **JWT Token 的特性**导致的：

1. **JWT Token 是无状态的**
   - Token 一旦签发，其中的信息就是固定的
   - Token 在过期前一直有效
   - 服务器无法主动使某个 Token 失效（除非使用黑名单机制）

2. **权限检查的时机**
   ```
   用户请求 -> JWT 中间件验证 Token -> 提取 username -> Casbin 检查权限
   ```
   - Casbin 使用的是 `username` 来检查权限
   - Casbin 中的数据已经更新
   - **但 Token 本身没有过期，用户还在使用旧的 Token**

3. **关键点**
   - Casbin 的权限检查是**实时的**，基于当前数据库/内存中的策略
   - 但用户的身份验证是基于 **JWT Token 中的静态信息**
   - 这两者之间没有直接关系

### 解决方案

#### 方案 1: 强制用户重新登录（推荐）

当更新用户角色后，要求用户重新登录获取新的 Token。

**实现方式 A: 返回特殊状态码**

```go
func (s *userService) UpdateUserRoles(ctx context.Context, userID uint, roleIDs []int) errcode.ErrorCode {
    // ... 更新数据库和 Casbin ...
    
    // 返回特殊状态码，提示前端需要重新登录
    return errcode.RoleUpdatedNeedRelogin
}
```

前端收到这个状态码后：
```javascript
if (response.code === 'ROLE_UPDATED_NEED_RELOGIN') {
    alert('您的角色已更新，请重新登录');
    logout();
    redirectToLogin();
}
```

**实现方式 B: 使用 Token 版本号**

在 JWT Claims 中添加版本号：
```go
type Claims struct {
    UserID      uint64    `json:"user_id"`
    Username    string    `json:"username"`
    TokenVersion int      `json:"token_version"` // 新增
    // ...
}
```

在数据库中记录用户的 token_version：
```sql
ALTER TABLE core_users ADD COLUMN token_version INT DEFAULT 1;
```

更新角色时递增版本号：
```go
func (s *userService) UpdateUserRoles(ctx context.Context, userID uint, roleIDs []int) errcode.ErrorCode {
    // 更新角色
    dao.AssignRolesToUser(tx, int(userID), roleIDs)
    
    // 递增 token 版本号
    tx.Model(&model_core.CoreUser{}).
        Where("id = ?", userID).
        Update("token_version", gorm.Expr("token_version + 1"))
    
    // 同步 Casbin
    middleware.GetCasbinUpdater().ImmediateUpdateUserRole(int(userID), username)
    
    return errcode.OK
}
```

在 JWT 中间件中验证版本号：
```go
func (m *Manager) AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, _ := m.ValidateAccessToken(token)
        
        // 从数据库获取当前版本号
        var user model_core.CoreUser
        dao.Db.GetDB().Where("id = ?", claims.UserID).First(&user)
        
        // 比较版本号
        if claims.TokenVersion < user.TokenVersion {
            response.ErrorWithStatus(c, http.StatusUnauthorized, 
                errcode.TokenExpired.WithMessage("Token已失效，请重新登录"))
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

#### 方案 2: 使用 Redis Token 黑名单

在更新角色时，将旧 Token 加入黑名单：

```go
func (s *userService) UpdateUserRoles(ctx context.Context, userID uint, roleIDs []int) errcode.ErrorCode {
    // 更新角色
    dao.AssignRolesToUser(tx, int(userID), roleIDs)
    
    // 同步 Casbin
    middleware.GetCasbinUpdater().ImmediateUpdateUserRole(int(userID), username)
    
    // 将用户的所有 Token 加入黑名单
    redis_client.GetManager().Set(
        fmt.Sprintf("token:blacklist:user:%d", userID),
        "1",
        24*time.Hour, // Token 的最大有效期
    )
    
    return errcode.OK
}
```

在 JWT 中间件中检查黑名单：
```go
func (m *Manager) AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, _ := m.ValidateAccessToken(token)
        
        // 检查黑名单
        key := fmt.Sprintf("token:blacklist:user:%d", claims.UserID)
        if redis_client.GetManager().Exists(key) {
            response.ErrorWithStatus(c, http.StatusUnauthorized, 
                errcode.TokenRevoked.WithMessage("Token已被撤销，请重新登录"))
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

#### 方案 3: 缩短 Token 有效期 + Refresh Token

- Access Token 有效期设置为 15 分钟
- Refresh Token 有效期设置为 7 天
- 用户角色更新后，最多 15 分钟后自动生效

```go
// 生成 Token 时
accessToken, _ := m.GenerateAccessToken(claims, 15*time.Minute)  // 15 分钟
refreshToken, _ := m.GenerateRefreshToken(claims, 7*24*time.Hour) // 7 天
```

#### 方案 4: WebSocket 实时通知（高级）

当角色更新时，通过 WebSocket 通知前端：

```go
func (s *userService) UpdateUserRoles(ctx context.Context, userID uint, roleIDs []int) errcode.ErrorCode {
    // 更新角色和 Casbin
    // ...
    
    // 发送 WebSocket 通知
    websocket.SendToUser(userID, &Message{
        Type: "ROLE_UPDATED",
        Data: map[string]interface{}{
            "message": "您的角色已更新，请刷新页面",
        },
    })
    
    return errcode.OK
}
```

前端收到通知后：
```javascript
websocket.on('ROLE_UPDATED', () => {
    alert('您的角色已更新，请重新登录');
    logout();
});
```

### 推荐方案对比

| 方案 | 实时性 | 复杂度 | 用户体验 | 推荐度 |
|------|--------|--------|---------|--------|
| 强制重新登录 | ⭐⭐⭐⭐⭐ | ⭐ | ⭐⭐ | ⭐⭐⭐⭐ |
| Token 版本号 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| Redis 黑名单 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| 短期 Token | ⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| WebSocket 通知 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |

### 最佳实践

**生产环境推荐组合：**

1. **Token 版本号机制**（主要方案）
   - 实时性好
   - 用户体验佳
   - 实现复杂度适中

2. **短期 Access Token + Refresh Token**（辅助）
   - 提高安全性
   - 减少 Token 被盗用的风险

3. **定期同步**（保底）
   - Casbin 定期同步确保数据一致性
   - 即使有遗漏也能在几分钟内修复

### 调试步骤

当遇到权限问题时，按以下步骤排查：

#### 1. 验证数据库是否更新

```sql
-- 检查用户的角色
SELECT u.id, u.username, r.name as role_name
FROM core_users u
JOIN core_user_roles ur ON u.id = ur.user_id
JOIN core_roles r ON ur.role_id = r.id
WHERE u.id = ? AND ur.deleted_at IS NULL;

-- 检查角色的 API 权限
SELECT r.name as role_name, a.path, a.method
FROM core_roles r
JOIN core_role_apis ra ON r.id = ra.role_id
JOIN core_apis a ON ra.api_id = a.id
WHERE r.id = ? AND ra.deleted_at IS NULL;
```

#### 2. 验证 Casbin 是否同步

在代码中添加调试：

```go
// 在更新角色后
manager := middleware.GetCasbinManager()
manager.VerifySync(int(userID), username)
manager.DebugUserPermissions(username)
```

查看日志输出：
```
=== Verify Sync for user: alice (ID: 1) ===
Roles from database: [admin editor]
Roles from Casbin: [admin editor]
✓ Role admin is synced
✓ Role editor is synced
=== End Verify ===
```

#### 3. 测试权限检查

```go
manager := middleware.GetCasbinManager()
result := manager.TestPermission("alice", "/api/v1/users", "POST")
log.Print(result)
```

输出示例：
```
Testing permission for user: alice, path: /api/v1/users, method: POST
User roles: [admin]
Permission check result: true
✓ Permission granted!
```

#### 4. 检查 JWT Token

解码用户的 JWT Token，查看其中的信息：

```go
claims, _ := jwtManager.ValidateAccessToken(token)
log.Printf("Token UserID: %d", claims.UserID)
log.Printf("Token Username: %s", claims.Username)
log.Printf("Token IssuedAt: %s", time.Unix(claims.IssuedAt, 0))
log.Printf("Token ExpiresAt: %s", time.Unix(claims.ExpiresAt, 0))
```

#### 5. 对比 Token 签发时间和角色更新时间

```sql
-- 查看用户角色的更新时间
SELECT updated_at FROM core_user_roles 
WHERE user_id = ? 
ORDER BY updated_at DESC 
LIMIT 1;
```

如果 Token 签发时间早于角色更新时间，说明用户需要重新登录。

### 总结

**问题的本质**：
- ✅ Casbin 工作正常
- ✅ 权限同步正常
- ❌ 用户使用的是旧的 JWT Token

**解决方案**：
- 🎯 **推荐**：实现 Token 版本号机制
- 🎯 **备选**：Redis 黑名单机制
- 🎯 **简单**：强制用户重新登录
- 🎯 **长期**：缩短 Token 有效期

**关键点**：
- JWT Token 是无状态的，一旦签发就无法修改
- 权限变更后，需要有机制让旧 Token 失效
- Casbin 的权限检查是实时的，但身份验证依赖 Token

### 相关文件

- `internal/casbin/debug_helper.go` - 调试辅助函数
- `internal/service/user_service.go` - 用户服务（已添加调试日志）
- `internal/middleware/casbin_rbac_middleware.go` - Casbin 中间件（已添加调试日志）

