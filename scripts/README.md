# Database Schema for RBAC System

## 概述

这是一个完整的基于角色的访问控制（RBAC）系统数据库设计，支持细粒度的权限管理、菜单管理、API管理和数据权限控制。

### 设计特点

✅ **无外键约束设计**: 所有表之间的关系通过应用层维护，提高性能和灵活性  
✅ **完整索引优化**: 为高频查询字段建立索引，支持条件索引  
✅ **软删除支持**: 所有核心表支持软删除，数据可恢复  
✅ **详细注释说明**: 每个表和字段都有清晰的注释  

### 为什么不使用外键？

1. **性能优势**: 避免外键检查开销，提高INSERT/UPDATE/DELETE性能
2. **灵活性**: 便于数据迁移、分库分表和跨数据库操作
3. **避免死锁**: 减少因外键约束导致的数据库死锁问题
4. **应用层控制**: 数据完整性由应用层保证，更灵活可控
5. **批量操作**: 批量删除和更新操作更高效

> **注意**: 虽然没有数据库级别的外键约束，但应用层必须严格保证数据完整性。建议在删除操作前检查关联数据，或使用软删除。

## 数据库表结构

### 1. 核心用户管理 (Core User Management)

#### `core_users` - 用户表
存储用户基本信息和认证数据。

**主要字段：**
- `username`: 用户名（唯一）
- `password_hash`: 密码哈希
- `email`: 邮箱（唯一）
- `status`: 用户状态（1:活跃, 2:未激活, 3:锁定, 4:待审核）
- `extra_data`: JSONB格式的扩展数据

**索引：**
- `username`, `email`, `status` 上的条件索引（排除软删除记录）

---

### 2. RBAC 角色管理 (Role Management)

#### `core_roles` - 角色表
支持层级结构的角色定义。

**主要字段：**
- `name`: 角色名称（唯一标识）
- `display_name`: 显示名称
- `parent_id`: 父角色ID（支持角色继承）
- `level`: 角色层级（0为根级别）
- `is_system`: 是否系统角色（系统角色不可删除或修改）

**特性：**
- ✅ 支持角色层级继承
- ✅ 系统角色保护
- ✅ 软删除支持

#### `core_user_roles` - 用户角色关联表
多对多关系，一个用户可以拥有多个角色。

---

### 3. RBAC 权限管理 (Permission Management)

#### `core_permissions` - 权限表
细粒度的权限定义。

**主要字段：**
- `name`: 权限名称（唯一）
- `resource_type`: 资源类型（menu, api, button, data等）
- `resource_id`: 资源标识（支持通配符*）
- `action`: 操作类型（read, write, delete, execute等）

**示例权限：**
```
user_read: resource_type=user, resource_id=*, action=read
user_write: resource_type=user, resource_id=*, action=write
api_execute: resource_type=api, resource_id=/api/v1/users, action=execute
```

#### `core_role_permissions` - 角色权限关联表
定义角色拥有哪些权限。

---

### 4. 菜单与导航管理 (Menu & Navigation)

#### `core_menus` - 菜单表
树形结构的菜单定义。

**主要字段：**
- `menu_type`: 菜单类型（1:目录, 2:菜单, 3:按钮/操作）
- `parent_id`: 父菜单ID
- `level`: 菜单层级
- `is_hidden`: 是否隐藏
- `is_cached`: 是否缓存页面组件
- `is_affix`: 是否固定在标签栏

**特性：**
- ✅ 支持无限层级菜单树
- ✅ 支持目录、菜单、按钮三种类型
- ✅ 支持路由缓存和固定标签

#### `core_menu_buttons` - 菜单按钮表
定义菜单页面上的操作按钮。

**示例：**
- 用户管理页面：添加、编辑、删除、重置密码、分配角色按钮
- 角色管理页面：添加、编辑、删除、分配菜单、分配API按钮

#### `core_role_menus` - 角色菜单关联表
定义角色可以访问哪些菜单。

---

### 5. API 资源管理 (API Management)

#### `core_apis` - API表
API端点定义和分组。

**主要字段：**
- `path`: API路径
- `method`: HTTP方法（GET, POST, PUT, DELETE等）
- `api_group`: API分组（用于分类管理）

**特性：**
- ✅ 支持RESTful API管理
- ✅ 支持API分组
- ✅ path + method 唯一约束

#### `core_role_apis` - 角色API关联表
定义角色可以访问哪些API。

---

### 6. Casbin 策略存储 (Casbin Policy)

#### `casbin_rule` - Casbin规则表
存储Casbin的RBAC策略规则。

**策略类型：**
- `p`: 权限策略（subject, object, action）
- `g`: 角色分组（user, role）

**示例规则：**
```
p, super_admin, /*, *                    # 超级管理员访问所有资源
p, manager, /api/v1/users/*, GET         # 管理员可以读取用户API
g, admin, super_admin                    # admin用户拥有super_admin角色
```

---

### 7. 数据权限管理 (Data Permission)

#### `core_data_scopes` - 数据范围表
定义数据级别的权限范围。

**范围类型：**
1. **全部数据** (scope_all): 可以访问所有数据
2. **自定义数据** (scope_custom): 访问自定义范围的数据
3. **部门数据** (scope_department): 只能访问本部门数据
4. **部门及下级数据** (scope_department_sub): 访问本部门及下级部门数据
5. **仅本人数据** (scope_self): 只能访问自己的数据

#### `core_role_data_scopes` - 角色数据范围关联表
定义角色的数据访问范围。

**应用场景：**
- 超级管理员：可以看到所有用户数据
- 部门经理：只能看到本部门及下级部门的用户数据
- 普通用户：只能看到自己的数据

---

### 8. 审计与日志 (Audit & Logging)

#### `operation_logs` - 操作日志表
记录所有用户操作，用于安全审计和合规。

**记录内容：**
- 用户信息
- 操作动作
- 请求路径和方法
- IP地址和User-Agent
- 请求和响应内容
- 状态码和错误信息
- 响应延迟

#### `login_logs` - 登录日志表
记录用户登录历史。

**记录内容：**
- 登录类型（密码、OAuth、SSO、Token）
- IP地址和位置
- 登录状态（成功/失败）

---

## 数据库关系图

```
core_users ──┬── core_user_roles ── core_roles ──┬── core_role_permissions ── core_permissions
             │                                    ├── core_role_menus ── core_menus
             │                                    ├── core_role_apis ── core_apis
             │                                    └── core_role_data_scopes ── core_data_scopes
             │
             ├── operation_logs
             └── login_logs

core_menus ── core_menu_buttons

casbin_rule (独立的策略存储)
```

---

## 使用方法

### 1. 初始化数据库

```bash
# 创建表结构
psql -U postgres -d your_database -f init.sql

# 插入初始数据
psql -U postgres -d your_database -f seed.sql
```

### 2. 默认账户

初始化后会创建以下默认账户（密码均为：`admin123`）：

| 用户名 | 角色 | 邮箱 | 说明 |
|--------|------|------|------|
| admin | super_admin | admin@example.com | 超级管理员 |
| manager | manager | manager@example.com | 部门管理员 |
| user | user | user@example.com | 普通用户 |

**⚠️ 安全提示：** 生产环境请立即修改默认密码！

### 3. 权限检查流程

```
1. 用户登录 → 获取用户角色
2. 根据角色ID → 查询角色拥有的权限/菜单/API
3. Casbin验证 → 检查用户是否有权限访问资源
4. 数据权限过滤 → 根据数据范围过滤查询结果
5. 记录操作日志 → 审计追踪
```

---

## 核心特性

### ✅ 完整的RBAC支持
- 用户-角色-权限三层模型
- 角色继承和层级管理
- 细粒度的权限控制

### ✅ 多维度权限控制
- **菜单权限**: 控制用户可以看到哪些菜单
- **API权限**: 控制用户可以调用哪些API
- **按钮权限**: 控制页面上哪些按钮可见
- **数据权限**: 控制用户可以访问哪些数据

### ✅ 灵活的资源管理
- 支持菜单树形结构
- 支持API分组管理
- 支持自定义权限资源

### ✅ Casbin集成
- 使用Casbin进行策略执行
- 支持复杂的访问控制逻辑
- 高性能的权限验证

### ✅ 数据级权限
- 支持5种数据范围类型
- 可按部门/角色过滤数据
- 灵活的数据权限配置

### ✅ 完善的审计功能
- 操作日志记录
- 登录历史追踪
- 安全合规支持

### ✅ 软删除支持
- 所有核心表支持软删除
- 数据可恢复
- 保留历史记录

### ✅ 高性能索引
- 关键字段建立索引
- 条件索引优化查询
- 外键约束保证数据一致性

---

## 扩展建议

### 1. 组织架构支持
如需支持部门/组织架构，可添加：
```sql
CREATE TABLE core_departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    parent_id INT,
    level INT DEFAULT 0,
    ...
);

ALTER TABLE core_users ADD COLUMN department_id INT;
```

### 2. 权限缓存
建议在应用层实现权限缓存：
- Redis缓存用户权限
- 角色变更时清除相关缓存
- 设置合理的过期时间

### 3. 动态权限
可以扩展 `core_permissions` 表支持动态权限：
- 添加 `condition` 字段存储权限条件
- 支持基于时间、IP等条件的动态权限

### 4. 审批流程
如需支持权限审批，可添加：
```sql
CREATE TABLE permission_requests (
    id SERIAL PRIMARY KEY,
    user_id INT,
    resource_type VARCHAR(32),
    resource_id VARCHAR(128),
    reason TEXT,
    status SMALLINT,
    ...
);
```

---

## 性能优化建议

1. **索引优化**
   - 根据实际查询模式添加复合索引
   - 定期分析慢查询并优化

2. **分区表**
   - 对于日志表，可以按时间分区
   - 提高大数据量下的查询性能

3. **缓存策略**
   - 缓存用户权限信息
   - 缓存菜单树结构
   - 缓存角色-权限映射

4. **定期清理**
   - 定期归档或清理旧日志
   - 清理软删除的过期数据

---

## 安全建议

1. **密码安全**
   - 使用bcrypt等强哈希算法
   - 实施密码复杂度策略
   - 定期强制修改密码

2. **访问控制**
   - 实施最小权限原则
   - 定期审查权限分配
   - 监控异常访问行为

3. **审计日志**
   - 启用所有敏感操作的日志记录
   - 定期审查操作日志
   - 保留足够长的日志历史

4. **数据保护**
   - 敏感数据加密存储
   - 实施数据脱敏策略
   - 控制日志中的敏感信息

---

## 常见问题

### Q: 如何实现角色继承？
A: 使用 `parent_id` 字段构建角色树，在权限检查时递归查询父角色的权限。

### Q: 如何实现动态菜单？
A: 根据用户角色查询 `core_role_menus`，返回该角色可访问的菜单列表，前端根据菜单数据动态生成路由。

### Q: 如何实现按钮级权限？
A: 通过 `core_menu_buttons` 定义按钮权限码，前端根据权限码控制按钮显示/隐藏。

### Q: 如何实现数据权限？
A: 在查询时根据用户的 `data_scope` 添加WHERE条件，过滤用户可访问的数据范围。

### Q: Casbin规则如何同步？
A: 在修改角色权限时，同步更新 `casbin_rule` 表，或使用Casbin的Adapter自动同步。

---

## 版本历史

- **v1.0** (2025-11-11)
  - 初始版本
  - 完整的RBAC支持
  - 多维度权限控制
  - 审计日志功能

---

## 许可证

MIT License

