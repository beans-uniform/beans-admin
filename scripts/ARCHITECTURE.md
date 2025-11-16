# RBAC 系统架构设计文档

## 系统架构概览

本系统采用完整的 RBAC (Role-Based Access Control) 模型，支持多维度的权限控制和细粒度的访问管理。

## 核心设计理念

### 1. 多层权限模型

```
用户 (User)
  ↓ (多对多)
角色 (Role) ← 支持层级继承
  ↓ (多对多)
权限 (Permission)
  ↓
资源 (Resource: Menu/API/Button/Data)
```

### 2. 权限控制维度

| 维度 | 说明 | 应用场景 |
|------|------|----------|
| **菜单权限** | 控制用户可见的菜单项 | 前端路由控制、导航菜单显示 |
| **API权限** | 控制用户可调用的API | 后端接口访问控制 |
| **按钮权限** | 控制页面操作按钮 | 前端按钮显示/隐藏 |
| **数据权限** | 控制用户可访问的数据范围 | 数据查询过滤 |

---

## 数据库 ER 图

### 核心关系图

```mermaid
erDiagram
    core_users ||--o{ core_user_roles : has
    core_roles ||--o{ core_user_roles : belongs_to
    core_roles ||--o{ core_role_permissions : has
    core_permissions ||--o{ core_role_permissions : belongs_to
    core_roles ||--o{ core_role_menus : has
    core_menus ||--o{ core_role_menus : belongs_to
    core_roles ||--o{ core_role_apis : has
    core_apis ||--o{ core_role_apis : belongs_to
    core_roles ||--o{ core_role_data_scopes : has
    core_data_scopes ||--o{ core_role_data_scopes : belongs_to
    core_menus ||--o{ core_menu_buttons : has
    core_users ||--o{ operation_logs : creates
    core_users ||--o{ login_logs : creates
    
    core_users {
        int id PK
        string username UK
        string password_hash
        string email UK
        int status
    }
    
    core_roles {
        int id PK
        string name UK
        int parent_id FK
        int level
        bool is_system
    }
    
    core_permissions {
        int id PK
        string name UK
        string resource_type
        string resource_id
        string action
    }
    
    core_menus {
        int id PK
        string name
        string path
        int parent_id FK
        int menu_type
    }
    
    core_apis {
        int id PK
        string path
        string method
        string api_group
    }
```

---

## 权限检查流程

### 1. 用户登录流程

```
┌─────────────┐
│ 用户登录请求 │
└──────┬──────┘
       │
       ↓
┌─────────────────┐
│ 验证用户名/密码  │
└──────┬──────────┘
       │
       ↓
┌─────────────────┐
│ 查询用户角色     │
│ (core_user_roles)│
└──────┬──────────┘
       │
       ↓
┌─────────────────────┐
│ 加载角色权限         │
│ - 菜单权限           │
│ - API权限            │
│ - 数据权限           │
└──────┬──────────────┘
       │
       ↓
┌─────────────────┐
│ 生成JWT Token   │
│ (包含权限信息)   │
└──────┬──────────┘
       │
       ↓
┌─────────────────┐
│ 缓存权限信息     │
│ (Redis)         │
└──────┬──────────┘
       │
       ↓
┌─────────────────┐
│ 返回Token和      │
│ 用户信息         │
└─────────────────┘
```

### 2. API访问控制流程

```
┌──────────────┐
│ API 请求      │
└──────┬───────┘
       │
       ↓
┌──────────────────┐
│ JWT 中间件验证    │
│ - 验证Token有效性 │
└──────┬───────────┘
       │
       ↓
┌──────────────────┐
│ 提取用户角色      │
└──────┬───────────┘
       │
       ↓
┌──────────────────────┐
│ Casbin 权限验证       │
│ - 检查角色是否有权限  │
│ - 匹配 API 路径和方法 │
└──────┬───────────────┘
       │
       ├─ 无权限 → 返回 403
       │
       ↓ 有权限
┌──────────────────┐
│ 数据权限过滤      │
│ - 根据数据范围    │
│ - 添加查询条件    │
└──────┬───────────┘
       │
       ↓
┌──────────────────┐
│ 执行业务逻辑      │
└──────┬───────────┘
       │
       ↓
┌──────────────────┐
│ 记录操作日志      │
└──────┬───────────┘
       │
       ↓
┌──────────────────┐
│ 返回响应          │
└──────────────────┘
```

### 3. 菜单加载流程

```
┌──────────────┐
│ 前端请求菜单  │
└──────┬───────┘
       │
       ↓
┌──────────────────────┐
│ 根据用户角色查询      │
│ core_role_menus      │
└──────┬───────────────┘
       │
       ↓
┌──────────────────────┐
│ 查询菜单详细信息      │
│ core_menus           │
└──────┬───────────────┘
       │
       ↓
┌──────────────────────┐
│ 构建菜单树结构        │
│ - 递归处理父子关系    │
│ - 按 sort 排序        │
└──────┬───────────────┘
       │
       ↓
┌──────────────────────┐
│ 查询菜单按钮权限      │
│ core_menu_buttons    │
└──────┬───────────────┘
       │
       ↓
┌──────────────────────┐
│ 返回菜单树和按钮权限  │
└──────────────────────┘
```

---

## 数据权限实现

### 数据范围类型

```go
type DataScopeType int

const (
    DataScopeAll           DataScopeType = 1  // 全部数据
    DataScopeCustom        DataScopeType = 2  // 自定义数据
    DataScopeDepartment    DataScopeType = 3  // 本部门数据
    DataScopeDeptAndSub    DataScopeType = 4  // 本部门及下级数据
    DataScopeSelf          DataScopeType = 5  // 仅本人数据
)
```

### SQL 查询示例

#### 1. 全部数据权限
```sql
-- 超级管理员，无需添加过滤条件
SELECT * FROM core_users WHERE deleted_at IS NULL;
```

#### 2. 部门数据权限
```sql
-- 只能查看本部门的用户
SELECT * FROM core_users 
WHERE department_id = :current_user_department_id 
  AND deleted_at IS NULL;
```

#### 3. 部门及下级数据权限
```sql
-- 可以查看本部门及所有下级部门的用户
SELECT * FROM core_users 
WHERE department_id IN (
    WITH RECURSIVE dept_tree AS (
        SELECT id FROM core_departments WHERE id = :current_user_department_id
        UNION ALL
        SELECT d.id FROM core_departments d
        INNER JOIN dept_tree dt ON d.parent_id = dt.id
    )
    SELECT id FROM dept_tree
)
AND deleted_at IS NULL;
```

#### 4. 仅本人数据权限
```sql
-- 只能查看自己的数据
SELECT * FROM core_users 
WHERE id = :current_user_id 
  AND deleted_at IS NULL;
```

---

## Casbin 策略配置

### 模型定义 (rbac_model.conf)

```ini
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && (r.act == p.act)
```

### 策略示例

```
# 策略规则 (p)
p, super_admin, /*, *                           # 超级管理员访问所有资源
p, admin, /api/v1/*, GET                        # 管理员可以读取所有API
p, admin, /api/v1/users/*, POST                 # 管理员可以创建用户
p, manager, /api/v1/users/*, GET                # 经理可以查看用户
p, user, /api/v1/auth/*, *                      # 普通用户只能访问认证接口

# 角色分组 (g)
g, alice, super_admin                           # alice 拥有 super_admin 角色
g, bob, admin                                   # bob 拥有 admin 角色
g, charlie, manager                             # charlie 拥有 manager 角色
```

### 权限检查代码示例

```go
// 检查用户是否有权限访问资源
func CheckPermission(enforcer *casbin.Enforcer, username, path, method string) bool {
    ok, err := enforcer.Enforce(username, path, method)
    if err != nil {
        log.Printf("Casbin enforce error: %v", err)
        return false
    }
    return ok
}

// 使用示例
if !CheckPermission(enforcer, "alice", "/api/v1/users", "GET") {
    return errors.New("permission denied")
}
```

---

## 缓存策略

### 1. 用户权限缓存

```
Key: user:permissions:{user_id}
Value: {
    "roles": ["admin", "manager"],
    "permissions": ["user:read", "user:write", ...],
    "menus": [1, 2, 3, ...],
    "apis": [10, 11, 12, ...],
    "data_scope": 1
}
TTL: 3600 seconds (1 hour)
```

### 2. 角色权限缓存

```
Key: role:permissions:{role_id}
Value: {
    "permissions": [...],
    "menus": [...],
    "apis": [...]
}
TTL: 7200 seconds (2 hours)
```

### 3. 菜单树缓存

```
Key: menu:tree:{role_id}
Value: [
    {
        "id": 1,
        "name": "dashboard",
        "children": [...]
    },
    ...
]
TTL: 3600 seconds (1 hour)
```

### 缓存更新策略

```go
// 角色权限变更时，清除相关缓存
func InvalidateRoleCache(roleID int) {
    // 清除角色缓存
    cache.Delete(fmt.Sprintf("role:permissions:%d", roleID))
    
    // 清除所有拥有该角色的用户缓存
    userIDs := getUserIDsByRole(roleID)
    for _, userID := range userIDs {
        cache.Delete(fmt.Sprintf("user:permissions:%d", userID))
        cache.Delete(fmt.Sprintf("menu:tree:%d", userID))
    }
    
    // 重新加载 Casbin 策略
    enforcer.LoadPolicy()
}
```

---

## 性能优化方案

### 1. 数据库优化

#### 索引策略
```sql
-- 高频查询字段建立索引
CREATE INDEX idx_core_users_username ON core_users(username) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_user_roles_user_id ON core_user_roles(user_id) WHERE deleted_at IS NULL;

-- 复合索引优化关联查询
CREATE INDEX idx_core_role_menus_role_menu ON core_role_menus(role_id, menu_id);
CREATE INDEX idx_casbin_rule_v0_v1 ON casbin_rule(v0, v1);
```

#### 查询优化
```sql
-- 使用 JOIN 代替多次查询
SELECT m.* FROM core_menus m
INNER JOIN core_role_menus rm ON m.id = rm.menu_id
INNER JOIN core_user_roles ur ON rm.role_id = ur.role_id
WHERE ur.user_id = :user_id 
  AND m.deleted_at IS NULL
  AND rm.deleted_at IS NULL;
```

### 2. 应用层优化

#### 批量加载
```go
// 批量加载用户角色和权限
func LoadUserPermissions(userIDs []int) map[int]*UserPermissions {
    // 一次性查询所有用户的角色
    userRoles := batchQueryUserRoles(userIDs)
    
    // 一次性查询所有角色的权限
    roleIDs := extractRoleIDs(userRoles)
    rolePermissions := batchQueryRolePermissions(roleIDs)
    
    // 组装结果
    return assembleUserPermissions(userRoles, rolePermissions)
}
```

#### 懒加载
```go
// 权限信息懒加载
type UserContext struct {
    UserID      int
    roles       []string  // 延迟加载
    permissions []string  // 延迟加载
    menus       []Menu    // 延迟加载
}

func (uc *UserContext) GetRoles() []string {
    if uc.roles == nil {
        uc.roles = loadUserRoles(uc.UserID)
    }
    return uc.roles
}
```

### 3. 日志表优化

#### 分区表
```sql
-- 按月分区操作日志表
CREATE TABLE operation_logs_2025_01 PARTITION OF operation_logs
FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');

CREATE TABLE operation_logs_2025_02 PARTITION OF operation_logs
FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
```

#### 定期归档
```sql
-- 归档6个月前的日志
INSERT INTO operation_logs_archive 
SELECT * FROM operation_logs 
WHERE created_at < NOW() - INTERVAL '6 months';

DELETE FROM operation_logs 
WHERE created_at < NOW() - INTERVAL '6 months';
```

---

## 安全最佳实践

### 1. 密码安全

```go
import "golang.org/x/crypto/bcrypt"

// 密码哈希
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

// 密码验证
func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

### 2. SQL 注入防护

```go
// 使用参数化查询
db.Where("username = ? AND status = ?", username, status).Find(&users)

// 避免字符串拼接
// BAD: db.Where("username = '" + username + "'")
```

### 3. 权限校验

```go
// 每个敏感操作都要进行权限检查
func DeleteUser(ctx context.Context, userID int) error {
    currentUser := ctx.Value("user").(*User)
    
    // 检查是否有删除权限
    if !hasPermission(currentUser, "user:delete") {
        return errors.New("permission denied")
    }
    
    // 检查数据权限
    if !canAccessUser(currentUser, userID) {
        return errors.New("access denied")
    }
    
    return db.Delete(&User{}, userID).Error
}
```

### 4. 审计日志

```go
// 记录所有敏感操作
func AuditLog(ctx context.Context, action string, resource string, detail interface{}) {
    user := ctx.Value("user").(*User)
    
    log := OperationLog{
        UserID:   user.ID,
        Username: user.Username,
        Action:   action,
        Resource: resource,
        Detail:   toJSON(detail),
        IP:       getClientIP(ctx),
        UserAgent: getUserAgent(ctx),
    }
    
    db.Create(&log)
}
```

---

## 扩展功能建议

### 1. 组织架构管理

```sql
CREATE TABLE core_departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    code VARCHAR(32) UNIQUE,
    parent_id INT,
    level INT DEFAULT 0,
    leader_id INT,
    sort INT DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    CONSTRAINT fk_parent_dept FOREIGN KEY (parent_id) REFERENCES core_departments(id),
    CONSTRAINT fk_leader FOREIGN KEY (leader_id) REFERENCES core_users(id)
);

ALTER TABLE core_users ADD COLUMN department_id INT;
ALTER TABLE core_users ADD CONSTRAINT fk_user_dept 
    FOREIGN KEY (department_id) REFERENCES core_departments(id);
```

### 2. 权限申请审批

```sql
CREATE TABLE permission_requests (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    resource_type VARCHAR(32) NOT NULL,
    resource_id INT NOT NULL,
    action VARCHAR(32) NOT NULL,
    reason TEXT,
    status SMALLINT DEFAULT 1,  -- 1: pending, 2: approved, 3: rejected
    approver_id INT,
    approved_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    CONSTRAINT fk_requester FOREIGN KEY (user_id) REFERENCES core_users(id),
    CONSTRAINT fk_approver FOREIGN KEY (approver_id) REFERENCES core_users(id)
);
```

### 3. 临时权限

```sql
CREATE TABLE temporary_permissions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    permission_id INT NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    reason TEXT,
    granted_by INT,
    created_at TIMESTAMP DEFAULT NOW(),
    CONSTRAINT fk_temp_user FOREIGN KEY (user_id) REFERENCES core_users(id),
    CONSTRAINT fk_temp_permission FOREIGN KEY (permission_id) REFERENCES core_permissions(id),
    CONSTRAINT fk_granter FOREIGN KEY (granted_by) REFERENCES core_users(id)
);

CREATE INDEX idx_temp_permissions_active 
ON temporary_permissions(user_id, permission_id) 
WHERE NOW() BETWEEN start_time AND end_time;
```

---

## 监控和告警

### 1. 关键指标

- **权限检查耗时**: 监控 Casbin enforce 的执行时间
- **缓存命中率**: 监控权限缓存的命中率
- **异常访问**: 监控被拒绝的访问请求
- **权限变更**: 监控角色和权限的变更操作

### 2. 告警规则

```yaml
alerts:
  - name: HighPermissionDenialRate
    condition: permission_denied_rate > 10%
    severity: warning
    
  - name: UnauthorizedAccessAttempt
    condition: 403_error_count > 100 in 5m
    severity: critical
    
  - name: PermissionCacheHitRateLow
    condition: cache_hit_rate < 80%
    severity: warning
```

---

## 总结

本 RBAC 系统设计具有以下特点：

✅ **完整性**: 涵盖用户、角色、权限、资源的完整管理  
✅ **灵活性**: 支持多维度权限控制和自定义扩展  
✅ **高性能**: 通过缓存和索引优化实现高性能  
✅ **安全性**: 实施多层安全防护和审计机制  
✅ **可扩展**: 易于扩展组织架构、审批流程等功能  

该设计可以满足大多数企业级应用的权限管理需求。

