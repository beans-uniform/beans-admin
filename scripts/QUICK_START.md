# RBAC 系统快速开始指南

## 快速部署

### 1. 使用部署脚本（推荐）

```bash
cd scripts

# 查看帮助
./deploy.sh --help

# 使用默认配置部署
./deploy.sh

# 指定数据库配置
./deploy.sh -h localhost -p 5432 -d tx_admin -u postgres -w your_password

# 只初始化表结构
./deploy.sh --init-only

# 只插入种子数据
./deploy.sh --seed-only

# 删除已存在的数据库重新创建
./deploy.sh --drop
```

### 2. 手动部署

```bash
# 1. 创建数据库
psql -U postgres -c "CREATE DATABASE tx_admin;"

# 2. 初始化表结构
psql -U postgres -d tx_admin -f init.sql

# 3. 插入初始数据
psql -U postgres -d tx_admin -f seed.sql
```

### 3. 使用环境变量

```bash
# 设置环境变量
export DB_HOST=localhost
export DB_PORT=5432
export DB_NAME=tx_admin
export DB_USER=postgres
export DB_PASSWORD=your_password

# 运行部署脚本
./deploy.sh
```

---

## 默认账户

部署完成后，系统会创建以下默认账户：

| 用户名 | 密码 | 角色 | 权限 |
|--------|------|------|------|
| admin | admin123 | super_admin | 所有权限 |
| manager | admin123 | manager | 用户管理、角色管理、日志查看 |
| user | admin123 | user | 基础权限 |

> ⚠️ **安全提示**: 生产环境请立即修改默认密码！

---

## 验证部署

### 1. 检查表是否创建成功

```sql
-- 查看所有表
\dt

-- 应该看到以下表：
-- core_users
-- core_roles
-- core_user_roles
-- core_permissions
-- core_role_permissions
-- core_menus
-- core_menu_buttons
-- core_role_menus
-- core_apis
-- core_role_apis
-- core_data_scopes
-- core_role_data_scopes
-- casbin_rule
-- operation_logs
-- login_logs
```

### 2. 检查初始数据

```sql
-- 查看用户
SELECT id, username, email, status FROM core_users;

-- 查看角色
SELECT id, name, display_name, is_system FROM core_roles;

-- 查看用户角色关系
SELECT u.username, r.name as role_name
FROM core_users u
JOIN core_user_roles ur ON u.id = ur.user_id
JOIN core_roles r ON ur.role_id = r.id
WHERE u.deleted_at IS NULL 
  AND ur.deleted_at IS NULL 
  AND r.deleted_at IS NULL;
```

### 3. 检查权限配置

```sql
-- 查看角色权限
SELECT r.name as role_name, COUNT(rp.id) as permission_count
FROM core_roles r
LEFT JOIN core_role_permissions rp ON r.id = rp.role_id AND rp.deleted_at IS NULL
WHERE r.deleted_at IS NULL
GROUP BY r.id, r.name;

-- 查看角色菜单
SELECT r.name as role_name, COUNT(rm.id) as menu_count
FROM core_roles r
LEFT JOIN core_role_menus rm ON r.id = rm.role_id AND rm.deleted_at IS NULL
WHERE r.deleted_at IS NULL
GROUP BY r.id, r.name;

-- 查看角色API
SELECT r.name as role_name, COUNT(ra.id) as api_count
FROM core_roles r
LEFT JOIN core_role_apis ra ON r.id = ra.role_id AND ra.deleted_at IS NULL
WHERE r.deleted_at IS NULL
GROUP BY r.id, r.name;
```

---

## 常见操作

### 1. 创建新用户

```sql
-- 插入用户
INSERT INTO core_users (username, nickname, password_hash, email, status)
VALUES ('newuser', 'New User', '$2a$10$...', 'newuser@example.com', 1);

-- 分配角色（假设用户ID=4，角色ID=4）
INSERT INTO core_user_roles (user_id, role_id)
VALUES (4, 4);
```

### 2. 创建新角色

```sql
-- 插入角色
INSERT INTO core_roles (name, display_name, description, status)
VALUES ('developer', 'Developer', 'Developer role with API access', 1);

-- 分配权限（假设角色ID=6，权限ID=1,2,3）
INSERT INTO core_role_permissions (role_id, permission_id)
VALUES 
    (6, 1),
    (6, 2),
    (6, 3);

-- 分配菜单（假设角色ID=6，菜单ID=1,10）
INSERT INTO core_role_menus (role_id, menu_id)
VALUES 
    (6, 1),
    (6, 10);
```

### 3. 修改用户密码

```sql
-- 更新密码（使用bcrypt哈希）
UPDATE core_users 
SET password_hash = '$2a$10$new_hash_here', 
    updated_at = NOW()
WHERE username = 'admin';
```

### 4. 禁用用户

```sql
-- 禁用用户
UPDATE core_users 
SET status = 2, 
    updated_at = NOW()
WHERE username = 'someuser';

-- 启用用户
UPDATE core_users 
SET status = 1, 
    updated_at = NOW()
WHERE username = 'someuser';
```

### 5. 软删除用户

```sql
-- 软删除用户
UPDATE core_users 
SET deleted_at = NOW()
WHERE username = 'someuser';

-- 软删除用户的角色关系
UPDATE core_user_roles 
SET deleted_at = NOW()
WHERE user_id = (SELECT id FROM core_users WHERE username = 'someuser');

-- 恢复软删除的用户
UPDATE core_users 
SET deleted_at = NULL
WHERE username = 'someuser';
```

---

## 应用集成示例

### 1. Go (Golang) 集成

```go
package main

import (
    "github.com/casbin/casbin/v2"
    gormadapter "github.com/casbin/gorm-adapter/v3"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func main() {
    // Connect to database
    dsn := "host=localhost user=postgres password=your_password dbname=tx_admin port=5432"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        panic(err)
    }
    
    // Initialize Casbin adapter
    adapter, err := gormadapter.NewAdapterByDB(db)
    if err != nil {
        panic(err)
    }
    
    // Initialize Casbin enforcer
    enforcer, err := casbin.NewEnforcer("rbac_model.conf", adapter)
    if err != nil {
        panic(err)
    }
    
    // Load policies from database
    enforcer.LoadPolicy()
    
    // Check permission
    ok, err := enforcer.Enforce("admin", "/api/v1/users", "GET")
    if err != nil {
        panic(err)
    }
    
    if ok {
        println("Permission granted")
    } else {
        println("Permission denied")
    }
}
```

### 2. 用户登录示例

```go
func Login(username, password string) (*User, string, error) {
    // 1. Query user
    var user User
    if err := db.Where("username = ? AND deleted_at IS NULL", username).
        First(&user).Error; err != nil {
        return nil, "", errors.New("invalid username or password")
    }
    
    // 2. Check user status
    if user.Status != UserStatusActive {
        return nil, "", errors.New("user is not active")
    }
    
    // 3. Verify password
    if !CheckPassword(password, user.PasswordHash) {
        // Record failed login
        RecordLoginLog(user.ID, username, LoginTypPassword, false, "invalid password")
        return nil, "", errors.New("invalid username or password")
    }
    
    // 4. Load user roles
    var roles []Role
    db.Table("core_roles r").
        Joins("JOIN core_user_roles ur ON r.id = ur.role_id").
        Where("ur.user_id = ? AND ur.deleted_at IS NULL AND r.deleted_at IS NULL", user.ID).
        Find(&roles)
    
    // 5. Generate JWT token
    token, err := GenerateToken(user.ID, username, roles)
    if err != nil {
        return nil, "", err
    }
    
    // 6. Update last login time
    db.Model(&user).Update("last_login_at", time.Now())
    
    // 7. Record successful login
    RecordLoginLog(user.ID, username, LoginTypePassword, true, "login success")
    
    return &user, token, nil
}
```

### 3. 权限检查中间件

```go
func PermissionMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get user from context
        user, exists := c.Get("user")
        if !exists {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort()
            return
        }
        
        username := user.(*User).Username
        path := c.Request.URL.Path
        method := c.Request.Method
        
        // Check permission with Casbin
        ok, err := enforcer.Enforce(username, path, method)
        if err != nil {
            c.JSON(500, gin.H{"error": "permission check failed"})
            c.Abort()
            return
        }
        
        if !ok {
            c.JSON(403, gin.H{"error": "permission denied"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

### 4. 获取用户菜单

```go
func GetUserMenus(userID int) ([]Menu, error) {
    var menus []Menu
    
    // Query menus by user's roles
    err := db.Table("core_menus m").
        Joins("JOIN core_role_menus rm ON m.id = rm.menu_id").
        Joins("JOIN core_user_roles ur ON rm.role_id = ur.role_id").
        Where("ur.user_id = ?", userID).
        Where("m.deleted_at IS NULL").
        Where("rm.deleted_at IS NULL").
        Where("ur.deleted_at IS NULL").
        Where("m.status = ?", 1).
        Order("m.sort ASC").
        Group("m.id").
        Find(&menus).Error
    
    if err != nil {
        return nil, err
    }
    
    // Build menu tree
    return BuildMenuTree(menus), nil
}

func BuildMenuTree(menus []Menu) []Menu {
    menuMap := make(map[int]*Menu)
    var rootMenus []Menu
    
    // Create menu map
    for i := range menus {
        menuMap[menus[i].ID] = &menus[i]
    }
    
    // Build tree structure
    for i := range menus {
        if menus[i].ParentID == nil {
            rootMenus = append(rootMenus, menus[i])
        } else {
            parent := menuMap[*menus[i].ParentID]
            if parent != nil {
                parent.Children = append(parent.Children, &menus[i])
            }
        }
    }
    
    return rootMenus
}
```

---

## 性能优化建议

### 1. 启用查询缓存

```go
// Cache user permissions
func GetUserPermissions(userID int) ([]Permission, error) {
    cacheKey := fmt.Sprintf("user:permissions:%d", userID)
    
    // Try to get from cache
    if cached, found := cache.Get(cacheKey); found {
        return cached.([]Permission), nil
    }
    
    // Query from database
    var permissions []Permission
    err := db.Table("core_permissions p").
        Joins("JOIN core_role_permissions rp ON p.id = rp.permission_id").
        Joins("JOIN core_user_roles ur ON rp.role_id = ur.role_id").
        Where("ur.user_id = ?", userID).
        Where("p.deleted_at IS NULL").
        Where("rp.deleted_at IS NULL").
        Where("ur.deleted_at IS NULL").
        Group("p.id").
        Find(&permissions).Error
    
    if err != nil {
        return nil, err
    }
    
    // Cache for 1 hour
    cache.Set(cacheKey, permissions, time.Hour)
    
    return permissions, nil
}
```

### 2. 使用连接池

```go
// Configure database connection pool
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
sqlDB, err := db.DB()

// SetMaxIdleConns sets the maximum number of connections in the idle connection pool
sqlDB.SetMaxIdleConns(10)

// SetMaxOpenConns sets the maximum number of open connections to the database
sqlDB.SetMaxOpenConns(100)

// SetConnMaxLifetime sets the maximum amount of time a connection may be reused
sqlDB.SetConnMaxLifetime(time.Hour)
```

### 3. 批量查询优化

```go
// Preload related data
var users []User
db.Preload("Roles").
    Preload("Roles.Permissions").
    Where("status = ?", UserStatusActive).
    Find(&users)
```

---

## 故障排查

### 1. 连接数据库失败

```bash
# 检查PostgreSQL是否运行
sudo systemctl status postgresql

# 检查端口是否开放
netstat -an | grep 5432

# 测试连接
psql -h localhost -U postgres -d tx_admin
```

### 2. 表创建失败

```bash
# 检查SQL语法
psql -U postgres -d tx_admin -f init.sql --echo-errors

# 查看错误日志
tail -f /var/log/postgresql/postgresql-*.log
```

### 3. 权限检查失败

```sql
-- 检查Casbin规则
SELECT * FROM casbin_rule WHERE ptype = 'p';
SELECT * FROM casbin_rule WHERE ptype = 'g';

-- 检查用户角色
SELECT u.username, r.name 
FROM core_users u
JOIN core_user_roles ur ON u.id = ur.user_id
JOIN core_roles r ON ur.role_id = r.id
WHERE u.username = 'admin';
```

---

## 下一步

1. 阅读 [README.md](README.md) 了解完整的系统设计
2. 阅读 [ARCHITECTURE.md](ARCHITECTURE.md) 了解架构细节
3. 阅读 [DATA_INTEGRITY.md](DATA_INTEGRITY.md) 了解数据完整性维护
4. 根据业务需求自定义角色和权限
5. 集成到你的应用程序中

---

## 获取帮助

如果遇到问题：

1. 检查 PostgreSQL 日志
2. 检查应用程序日志
3. 运行数据完整性检查脚本
4. 查看相关文档

---

## 许可证

MIT License

