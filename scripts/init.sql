-- ============================================
-- Core User Management
-- ============================================

-- core_users: User basic information
CREATE TABLE IF NOT EXISTS core_users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(64) UNIQUE NOT NULL,
    nickname VARCHAR(64),
    password_hash VARCHAR(256) NOT NULL,
    email VARCHAR(128) UNIQUE,
    phone VARCHAR(32),
    status SMALLINT DEFAULT 1,
    avatar TEXT,
    extra_data JSONB DEFAULT '{}',
    last_login_at TIMESTAMP DEFAULT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL
);
CREATE INDEX idx_core_users_username ON core_users(username) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_users_email ON core_users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_users_status ON core_users(status) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_users IS 'Core users table for authentication and authorization';
COMMENT ON COLUMN core_users.status IS '1: active, 2: inactive, 3: locked, 4: pending';
COMMENT ON COLUMN core_users.extra_data IS 'Extra data in JSON format for future extensibility';

-- ============================================
-- RBAC: Role Management
-- ============================================

-- core_roles: Role definition with hierarchy support
CREATE TABLE IF NOT EXISTS core_roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    display_name VARCHAR(64) NOT NULL,
    description TEXT,
    parent_id INT DEFAULT NULL,
    level INT DEFAULT 0,
    status SMALLINT DEFAULT 1,
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL
);
CREATE INDEX idx_core_roles_name ON core_roles(name) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_roles_parent_id ON core_roles(parent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_roles_status ON core_roles(status) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_roles IS 'Roles table with hierarchy support for RBAC';
COMMENT ON COLUMN core_roles.parent_id IS 'Parent role ID for role hierarchy';
COMMENT ON COLUMN core_roles.level IS 'Role level in hierarchy, 0 is root level';
COMMENT ON COLUMN core_roles.status IS '1: active, 2: inactive';
COMMENT ON COLUMN core_roles.is_system IS 'System role cannot be deleted or modified';

-- core_user_roles: User-Role relationship (Many-to-Many)
CREATE TABLE IF NOT EXISTS core_user_roles (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    role_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(user_id, role_id)
);
CREATE INDEX idx_core_user_roles_user_id ON core_user_roles(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_user_roles_role_id ON core_user_roles(role_id) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_user_roles IS 'User-Role relationship mapping (data integrity maintained by application layer)';
COMMENT ON COLUMN core_user_roles.user_id IS 'Reference to core_users.id';
COMMENT ON COLUMN core_user_roles.role_id IS 'Reference to core_roles.id';

-- ============================================
-- RBAC: Permission & Resource Management
-- ============================================

-- core_permissions: Permission definition
CREATE TABLE IF NOT EXISTS core_permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) UNIQUE NOT NULL,
    display_name VARCHAR(64) NOT NULL,
    description TEXT,
    resource_type VARCHAR(32) NOT NULL,
    resource_id VARCHAR(128),
    action VARCHAR(32) NOT NULL,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL
);
CREATE INDEX idx_core_permissions_name ON core_permissions(name) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_permissions_resource ON core_permissions(resource_type, resource_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_permissions_action ON core_permissions(action) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_permissions IS 'Permission definitions for fine-grained access control';
COMMENT ON COLUMN core_permissions.resource_type IS 'Resource type: menu, api, button, data, etc.';
COMMENT ON COLUMN core_permissions.resource_id IS 'Specific resource identifier, can be wildcard';
COMMENT ON COLUMN core_permissions.action IS 'Action: read, write, delete, execute, etc.';
COMMENT ON COLUMN core_permissions.status IS '1: active, 2: inactive';

-- core_role_permissions: Role-Permission relationship (Many-to-Many)
CREATE TABLE IF NOT EXISTS core_role_permissions (
    id SERIAL PRIMARY KEY,
    role_id INT NOT NULL,
    permission_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(role_id, permission_id)
);
CREATE INDEX idx_core_role_permissions_role_id ON core_role_permissions(role_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_role_permissions_permission_id ON core_role_permissions(permission_id) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_role_permissions IS 'Role-Permission relationship mapping (data integrity maintained by application layer)';
COMMENT ON COLUMN core_role_permissions.role_id IS 'Reference to core_roles.id';
COMMENT ON COLUMN core_role_permissions.permission_id IS 'Reference to core_permissions.id';

-- ============================================
-- Menu & Navigation Management
-- ============================================

-- core_menus: Menu/Navigation definition with tree structure
CREATE TABLE IF NOT EXISTS core_menus (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    title VARCHAR(64) NOT NULL,
    icon VARCHAR(64),
    path VARCHAR(128),
    component VARCHAR(128),
    redirect VARCHAR(128),
    parent_id INT DEFAULT NULL,
    sort INT DEFAULT 0,
    level INT DEFAULT 0,
    menu_type SMALLINT DEFAULT 1,
    is_hidden BOOLEAN DEFAULT FALSE,
    is_cached BOOLEAN DEFAULT FALSE,
    is_affix BOOLEAN DEFAULT FALSE,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL
);
CREATE INDEX idx_core_menus_parent_id ON core_menus(parent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_menus_sort ON core_menus(sort);
CREATE INDEX idx_core_menus_status ON core_menus(status) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_menus IS 'Menu and navigation tree structure';
COMMENT ON COLUMN core_menus.menu_type IS '1: directory, 2: menu, 3: button/action';
COMMENT ON COLUMN core_menus.level IS 'Menu level in tree, 0 is root level';
COMMENT ON COLUMN core_menus.is_cached IS 'Whether to cache the page component';
COMMENT ON COLUMN core_menus.is_affix IS 'Whether to affix in tags view';
COMMENT ON COLUMN core_menus.status IS '1: active, 2: inactive';

-- core_menu_buttons: Button/Action definition for menus
CREATE TABLE IF NOT EXISTS core_menu_buttons (
    id SERIAL PRIMARY KEY,
    menu_id INT NOT NULL,
    name VARCHAR(64) NOT NULL,
    display_name VARCHAR(64) NOT NULL,
    description TEXT,
    action_code VARCHAR(64) NOT NULL,
    sort INT DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(menu_id, action_code)
);
CREATE INDEX idx_core_menu_buttons_menu_id ON core_menu_buttons(menu_id) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_menu_buttons IS 'Button/Action definitions for menu items (data integrity maintained by application layer)';
COMMENT ON COLUMN core_menu_buttons.menu_id IS 'Reference to core_menus.id';
COMMENT ON COLUMN core_menu_buttons.action_code IS 'Action code for permission checking';

-- core_role_menus: Role-Menu relationship (Many-to-Many)
CREATE TABLE IF NOT EXISTS core_role_menus (
    id SERIAL PRIMARY KEY,
    role_id INT NOT NULL,
    menu_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(role_id, menu_id)
);
CREATE INDEX idx_core_role_menus_role_id ON core_role_menus(role_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_role_menus_menu_id ON core_role_menus(menu_id) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_role_menus IS 'Role-Menu relationship mapping (data integrity maintained by application layer)';
COMMENT ON COLUMN core_role_menus.role_id IS 'Reference to core_roles.id';
COMMENT ON COLUMN core_role_menus.menu_id IS 'Reference to core_menus.id';

-- ============================================
-- API & Resource Management
-- ============================================

-- core_apis: API endpoint definition
CREATE TABLE IF NOT EXISTS core_apis (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    path VARCHAR(256) NOT NULL,
    method VARCHAR(16) NOT NULL,
    description TEXT,
    api_group VARCHAR(64),
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(path, method)
);
CREATE INDEX idx_core_apis_path ON core_apis(path) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_apis_method ON core_apis(method) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_apis_group ON core_apis(api_group) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_apis IS 'API endpoint definitions for access control';
COMMENT ON COLUMN core_apis.api_group IS 'API group for categorization';
COMMENT ON COLUMN core_apis.status IS '1: active, 2: inactive';

-- core_role_apis: Role-API relationship (Many-to-Many)
CREATE TABLE IF NOT EXISTS core_role_apis (
    id SERIAL PRIMARY KEY,
    role_id INT NOT NULL,
    api_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(role_id, api_id)
);
CREATE INDEX idx_core_role_apis_role_id ON core_role_apis(role_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_role_apis_api_id ON core_role_apis(api_id) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_role_apis IS 'Role-API relationship mapping (data integrity maintained by application layer)';
COMMENT ON COLUMN core_role_apis.role_id IS 'Reference to core_roles.id';
COMMENT ON COLUMN core_role_apis.api_id IS 'Reference to core_apis.id';

-- ============================================
-- Casbin Policy Storage
-- ============================================

-- casbin_rule: Casbin policy rules storage
CREATE TABLE IF NOT EXISTS casbin_rule (
    id SERIAL PRIMARY KEY,
    ptype VARCHAR(32) NOT NULL,
    v0 VARCHAR(256),
    v1 VARCHAR(256),
    v2 VARCHAR(256),
    v3 VARCHAR(256),
    v4 VARCHAR(256),
    v5 VARCHAR(256)
);
CREATE INDEX idx_casbin_rule_ptype ON casbin_rule(ptype);
CREATE INDEX idx_casbin_rule_v0 ON casbin_rule(v0);
CREATE INDEX idx_casbin_rule_v0_v1 ON casbin_rule(v0, v1);
COMMENT ON TABLE casbin_rule IS 'Casbin policy rules for RBAC enforcement';
COMMENT ON COLUMN casbin_rule.ptype IS 'Policy type: p (policy) or g (grouping/role)';

-- ============================================
-- Data Permission Management
-- ============================================

-- core_data_scopes: Data scope definition for data-level permission
CREATE TABLE IF NOT EXISTS core_data_scopes (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) UNIQUE NOT NULL,
    display_name VARCHAR(64) NOT NULL,
    description TEXT,
    scope_type SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL
);
CREATE INDEX idx_core_data_scopes_name ON core_data_scopes(name) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_data_scopes IS 'Data scope definitions for data-level permission control';
COMMENT ON COLUMN core_data_scopes.scope_type IS '1: all, 2: custom, 3: department, 4: department_and_sub, 5: self';

-- core_role_data_scopes: Role-DataScope relationship
CREATE TABLE IF NOT EXISTS core_role_data_scopes (
    id SERIAL PRIMARY KEY,
    role_id INT NOT NULL,
    data_scope_id INT NOT NULL,
    resource_type VARCHAR(32),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL,
    UNIQUE(role_id, data_scope_id, resource_type)
);
CREATE INDEX idx_core_role_data_scopes_role_id ON core_role_data_scopes(role_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_core_role_data_scopes_data_scope_id ON core_role_data_scopes(data_scope_id) WHERE deleted_at IS NULL;
COMMENT ON TABLE core_role_data_scopes IS 'Role-DataScope relationship for data permission (data integrity maintained by application layer)';
COMMENT ON COLUMN core_role_data_scopes.role_id IS 'Reference to core_roles.id';
COMMENT ON COLUMN core_role_data_scopes.data_scope_id IS 'Reference to core_data_scopes.id';

-- ============================================
-- Audit & Logging
-- ============================================

-- operation_logs: Operation audit logs
CREATE TABLE IF NOT EXISTS operation_logs (
    id SERIAL PRIMARY KEY,
    user_id INT,
    username VARCHAR(64),
    action VARCHAR(128),
    method VARCHAR(16),
    path VARCHAR(256),
    ip VARCHAR(64),
    user_agent TEXT,
    request_body TEXT,
    response_body TEXT,
    status_code INT,
    error_message TEXT,
    latency_ms INT,
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_operation_logs_user_id ON operation_logs(user_id);
CREATE INDEX idx_operation_logs_created_at ON operation_logs(created_at);
CREATE INDEX idx_operation_logs_action ON operation_logs(action);
CREATE INDEX idx_operation_logs_path ON operation_logs(path);
COMMENT ON TABLE operation_logs IS 'Operation audit logs for security and compliance (data integrity maintained by application layer)';
COMMENT ON COLUMN operation_logs.user_id IS 'Reference to core_users.id (nullable)';

-- login_logs: User login history
CREATE TABLE IF NOT EXISTS login_logs (
    id SERIAL PRIMARY KEY,
    user_id INT,
    username VARCHAR(64),
    login_type SMALLINT DEFAULT 1,
    ip VARCHAR(64),
    user_agent TEXT,
    location VARCHAR(128),
    status SMALLINT DEFAULT 1,
    message TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_login_logs_user_id ON login_logs(user_id);
CREATE INDEX idx_login_logs_created_at ON login_logs(created_at);
CREATE INDEX idx_login_logs_status ON login_logs(status);
COMMENT ON TABLE login_logs IS 'User login history for security monitoring (data integrity maintained by application layer)';
COMMENT ON COLUMN login_logs.user_id IS 'Reference to core_users.id (nullable)';
COMMENT ON COLUMN login_logs.login_type IS '1: password, 2: oauth, 3: sso, 4: token';
COMMENT ON COLUMN login_logs.status IS '1: success, 2: failed';
