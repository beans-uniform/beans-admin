-- ============================================
-- Seed Data for RBAC System
-- ============================================

-- Insert default data scopes
INSERT INTO core_data_scopes (name, display_name, description, scope_type) VALUES
('scope_all', 'All Data', 'Access to all data', 1),
('scope_custom', 'Custom Data', 'Access to custom defined data', 2),
('scope_department', 'Department Data', 'Access to own department data', 3),
('scope_department_sub', 'Department and Sub Data', 'Access to own department and sub-departments data', 4),
('scope_self', 'Self Data', 'Access to own data only', 5);
-- ON CONFLICT (name) DO NOTHING;

-- Insert default roles
INSERT INTO core_roles (name, display_name, description, parent_id, level, status, is_system) VALUES
('super_admin', 'Super Administrator', 'System super administrator with all permissions', NULL, 0, 1, true),
('admin', 'Administrator', 'System administrator', NULL, 0, 1, true),
('manager', 'Manager', 'Department manager', NULL, 0, 1, false),
('user', 'Regular User', 'Regular user with basic permissions', NULL, 0, 1, false),
('guest', 'Guest', 'Guest user with read-only permissions', NULL, 0, 1, false);
-- ON CONFLICT (name) DO NOTHING;

-- Insert default admin user (password: admin123)
-- Note: This is a bcrypt hash of 'admin123', change it in production!
INSERT INTO core_users (username, nickname, password_hash, email, status) VALUES
('admin', 'System Admin', '$2a$10$2.0hD.mBvRsy9y0m/400y.sZsmRx982bzqTBPDg64FluPvFhQc8KG', 'admin@example.com', 1),
('manager', 'Manager User', '$2a$10$2.0hD.mBvRsy9y0m/400y.sZsmRx982bzqTBPDg64FluPvFhQc8KG', 'manager@example.com', 1),
('user', 'Regular User', '$2a$10$2.0hD.mBvRsy9y0m/400y.sZsmRx982bzqTBPDg64FluPvFhQc8KG', 'user@example.com', 1);
-- ON CONFLICT (username) DO NOTHING;

-- Assign roles to users
INSERT INTO core_user_roles (user_id, role_id) 
SELECT u.id, r.id FROM core_users u, core_roles r 
WHERE u.username = 'admin' AND r.name = 'super_admin';
-- ON CONFLICT (user_id, role_id) DO NOTHING;

INSERT INTO core_user_roles (user_id, role_id) 
SELECT u.id, r.id FROM core_users u, core_roles r 
WHERE u.username = 'manager' AND r.name = 'manager';
-- ON CONFLICT (user_id, role_id) DO NOTHING;

INSERT INTO core_user_roles (user_id, role_id) 
SELECT u.id, r.id FROM core_users u, core_roles r 
WHERE u.username = 'user' AND r.name = 'user';
-- ON CONFLICT (user_id, role_id) DO NOTHING;

-- Insert default menus (tree structure)
INSERT INTO core_menus (id, name, title, icon, path, component, parent_id, sort, level, menu_type, status) VALUES
-- Level 0: Main menus
(1, 'dashboard', 'Dashboard', 'dashboard', '/dashboard', 'views/dashboard/index', NULL, 1, 0, 2, 1),
(2, 'system', 'System Management', 'system', '/system', 'Layout', NULL, 2, 0, 1, 1),
(3, 'monitor', 'System Monitor', 'monitor', '/monitor', 'Layout', NULL, 3, 0, 1, 1),

-- Level 1: System sub-menus
(10, 'user', 'User Management', 'user', '/system/user', 'views/system/user/index', 2, 1, 1, 2, 1),
(11, 'role', 'Role Management', 'role', '/system/role', 'views/system/role/index', 2, 2, 1, 2, 1),
(12, 'menu', 'Menu Management', 'menu', '/system/menu', 'views/system/menu/index', 2, 3, 1, 2, 1),
(13, 'api', 'API Management', 'api', '/system/api', 'views/system/api/index', 2, 4, 1, 2, 1),
(14, 'permission', 'Permission Management', 'permission', '/system/permission', 'views/system/permission/index', 2, 5, 1, 2, 1),

-- Level 1: Monitor sub-menus
(20, 'operation_log', 'Operation Logs', 'log', '/monitor/operation-log', 'views/monitor/operation-log/index', 3, 1, 1, 2, 1),
(21, 'login_log', 'Login Logs', 'login', '/monitor/login-log', 'views/monitor/login-log/index', 3, 2, 1, 2, 1);
-- ON CONFLICT (id) DO NOTHING;

-- Reset sequence for menus
SELECT setval('core_menus_id_seq', (SELECT MAX(id) FROM core_menus));

-- Insert menu buttons for user management
INSERT INTO core_menu_buttons (menu_id, name, display_name, description, action_code, sort, status) VALUES
(10, 'user_add', 'Add User', 'Add new user', 'user:add', 1, 1),
(10, 'user_edit', 'Edit User', 'Edit user information', 'user:edit', 2, 1),
(10, 'user_delete', 'Delete User', 'Delete user', 'user:delete', 3, 1),
(10, 'user_reset_pwd', 'Reset Password', 'Reset user password', 'user:reset_pwd', 4, 1),
(10, 'user_assign_role', 'Assign Role', 'Assign role to user', 'user:assign_role', 5, 1),

-- Role management buttons
(11, 'role_add', 'Add Role', 'Add new role', 'role:add', 1, 1),
(11, 'role_edit', 'Edit Role', 'Edit role information', 'role:edit', 2, 1),
(11, 'role_delete', 'Delete Role', 'Delete role', 'role:delete', 3, 1),
(11, 'role_assign_menu', 'Assign Menu', 'Assign menu to role', 'role:assign_menu', 4, 1),
(11, 'role_assign_api', 'Assign API', 'Assign API to role', 'role:assign_api', 5, 1),
(11, 'role_assign_permission', 'Assign Permission', 'Assign permission to role', 'role:assign_permission', 6, 1),

-- Menu management buttons
(12, 'menu_add', 'Add Menu', 'Add new menu', 'menu:add', 1, 1),
(12, 'menu_edit', 'Edit Menu', 'Edit menu information', 'menu:edit', 2, 1),
(12, 'menu_delete', 'Delete Menu', 'Delete menu', 'menu:delete', 3, 1),

-- API management buttons
(13, 'api_add', 'Add API', 'Add new API', 'api:add', 1, 1),
(13, 'api_edit', 'Edit API', 'Edit API information', 'api:edit', 2, 1),
(13, 'api_delete', 'Delete API', 'Delete API', 'api:delete', 3, 1),

-- Permission management buttons
(14, 'permission_add', 'Add Permission', 'Add new permission', 'permission:add', 1, 1),
(14, 'permission_edit', 'Edit Permission', 'Edit permission information', 'permission:edit', 2, 1),
(14, 'permission_delete', 'Delete Permission', 'Delete permission', 'permission:delete', 3, 1);
-- ON CONFLICT (menu_id, action_code) DO NOTHING;

-- Assign all menus to super_admin role
INSERT INTO core_role_menus (role_id, menu_id)
SELECT r.id, m.id FROM core_roles r, core_menus m
WHERE r.name = 'super_admin';
-- ON CONFLICT (role_id, menu_id) DO NOTHING;

-- Assign basic menus to manager role
INSERT INTO core_role_menus (role_id, menu_id)
SELECT r.id, m.id FROM core_roles r, core_menus m
WHERE r.name = 'manager' AND m.id IN (1, 2, 10, 11, 3, 20, 21);
-- ON CONFLICT (role_id, menu_id) DO NOTHING;

-- Assign basic menus to user role
INSERT INTO core_role_menus (role_id, menu_id)
SELECT r.id, m.id FROM core_roles r, core_menus m
WHERE r.name = 'user' AND m.id IN (1);
-- ON CONFLICT (role_id, menu_id) DO NOTHING;

-- Insert default APIs
INSERT INTO core_apis (name, path, method, description, api_group, status) VALUES
-- Auth APIs
('login', '/api/v1/system/auth/login', 'POST', 'User login', 'auth', 1),
('logout', '/api/v1/system/auth/logout', 'POST', 'User logout', 'auth', 1),
('refresh_token', '/api/v1/system/auth/refresh', 'POST', 'Refresh token', 'auth', 1),
('get_user_info', '/api/v1/system/auth/info', 'GET', 'Get current user info', 'auth', 1),

-- User APIs
('list_users', '/api/v1/system/users', 'GET', 'List users', 'user', 1),
('get_user', '/api/v1/system/users/:id', 'GET', 'Get user by ID', 'user', 1),
('create_user', '/api/v1/system/users', 'POST', 'Create user', 'user', 1),
('update_user', '/api/v1/system/users/:id', 'PUT', 'Update user', 'user', 1),
('delete_user', '/api/v1/system/users/:id', 'DELETE', 'Delete user', 'user', 1),
('reset_user_password', '/api/v1/system/users/:id/reset-password', 'POST', 'Reset user password', 'user', 1),
('assign_user_roles', '/api/v1/system/users/:id/roles', 'POST', 'Assign roles to user', 'user', 1),

-- Role APIs
('list_roles', '/api/v1/system/roles', 'GET', 'List roles', 'role', 1),
('get_role', '/api/v1/system/roles/:id', 'GET', 'Get role by ID', 'role', 1),
('create_role', '/api/v1/system/roles', 'POST', 'Create role', 'role', 1),
('update_role', '/api/v1/system/roles/:id', 'PUT', 'Update role', 'role', 1),
('delete_role', '/api/v1/system/roles/:id', 'DELETE', 'Delete role', 'role', 1),
('assign_role_menus', '/api/v1/system/roles/:id/menus', 'POST', 'Assign menus to role', 'role', 1),
('assign_role_apis', '/api/v1/system/roles/:id/apis', 'POST', 'Assign APIs to role', 'role', 1),
('assign_role_permissions', '/api/v1/system/roles/:id/permissions', 'POST', 'Assign permissions to role', 'role', 1),

-- Menu APIs
('list_menus', '/api/v1/system/menus', 'GET', 'List menus', 'menu', 1),
('get_menu', '/api/v1/system/menus/:id', 'GET', 'Get menu by ID', 'menu', 1),
('create_menu', '/api/v1/system/menus', 'POST', 'Create menu', 'menu', 1),
('update_menu', '/api/v1/system/menus/:id', 'PUT', 'Update menu', 'menu', 1),
('delete_menu', '/api/v1/system/menus/:id', 'DELETE', 'Delete menu', 'menu', 1),
('get_menu_tree', '/api/v1/system/menus/tree', 'GET', 'Get menu tree', 'menu', 1),

-- API Management APIs
('list_apis', '/api/v1/system/apis', 'GET', 'List APIs', 'api', 1),
('get_api', '/api/v1/system/apis/:id', 'GET', 'Get API by ID', 'api', 1),
('create_api', '/api/v1/system/apis', 'POST', 'Create API', 'api', 1),
('update_api', '/api/v1/system/apis/:id', 'PUT', 'Update API', 'api', 1),
('delete_api', '/api/v1/system/apis/:id', 'DELETE', 'Delete API', 'api', 1),

-- Permission APIs
('list_permissions', '/api/v1/system/permissions', 'GET', 'List permissions', 'permission', 1),
('get_permission', '/api/v1/system/permissions/:id', 'GET', 'Get permission by ID', 'permission', 1),
('create_permission', '/api/v1/system/permissions', 'POST', 'Create permission', 'permission', 1),
('update_permission', '/api/v1/system/permissions/:id', 'PUT', 'Update permission', 'permission', 1),
('delete_permission', '/api/v1/system/permissions/:id', 'DELETE', 'Delete permission', 'permission', 1),

-- Log APIs
('list_operation_logs', '/api/v1/system/logs/operations', 'GET', 'List operation logs', 'log', 1),
('list_login_logs', '/api/v1/system/logs/logins', 'GET', 'List login logs', 'log', 1);
-- ON CONFLICT (path, method) DO NOTHING;

-- Assign all APIs to super_admin role
INSERT INTO core_role_apis (role_id, api_id)
SELECT r.id, a.id FROM core_roles r, core_apis a
WHERE r.name = 'super_admin'
ON CONFLICT (role_id, api_id) DO NOTHING;

-- Assign basic APIs to manager role
INSERT INTO core_role_apis (role_id, api_id)
SELECT r.id, a.id FROM core_roles r, core_apis a
WHERE r.name = 'manager' AND a.api_group IN ('auth', 'user', 'role', 'log')
ON CONFLICT (role_id, api_id) DO NOTHING;

-- Assign basic APIs to user role
INSERT INTO core_role_apis (role_id, api_id)
SELECT r.id, a.id FROM core_roles r, core_apis a
WHERE r.name = 'user' AND a.api_group = 'auth'
ON CONFLICT (role_id, api_id) DO NOTHING;

-- Insert default permissions
INSERT INTO core_permissions (name, display_name, description, resource_type, resource_id, action, status) VALUES
-- User permissions
('user_read', 'Read User', 'Read user information', 'user', '*', 'read', 1),
('user_write', 'Write User', 'Create and update user', 'user', '*', 'write', 1),
('user_delete', 'Delete User', 'Delete user', 'user', '*', 'delete', 1),

-- Role permissions
('role_read', 'Read Role', 'Read role information', 'role', '*', 'read', 1),
('role_write', 'Write Role', 'Create and update role', 'role', '*', 'write', 1),
('role_delete', 'Delete Role', 'Delete role', 'role', '*', 'delete', 1),

-- Menu permissions
('menu_read', 'Read Menu', 'Read menu information', 'menu', '*', 'read', 1),
('menu_write', 'Write Menu', 'Create and update menu', 'menu', '*', 'write', 1),
('menu_delete', 'Delete Menu', 'Delete menu', 'menu', '*', 'delete', 1),

-- API permissions
('api_read', 'Read API', 'Read API information', 'api', '*', 'read', 1),
('api_write', 'Write API', 'Create and update API', 'api', '*', 'write', 1),
('api_delete', 'Delete API', 'Delete API', 'api', '*', 'delete', 1),

-- Permission permissions
('permission_read', 'Read Permission', 'Read permission information', 'permission', '*', 'read', 1),
('permission_write', 'Write Permission', 'Create and update permission', 'permission', '*', 'write', 1),
('permission_delete', 'Delete Permission', 'Delete permission', 'permission', '*', 'delete', 1),

-- Log permissions
('log_read', 'Read Log', 'Read log information', 'log', '*', 'read', 1)
ON CONFLICT (name) DO NOTHING;

-- Assign all permissions to super_admin role
INSERT INTO core_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM core_roles r, core_permissions p
WHERE r.name = 'super_admin'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign read permissions to manager role
INSERT INTO core_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM core_roles r, core_permissions p
WHERE r.name = 'manager' AND p.action IN ('read', 'write')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign read-only permissions to user role
INSERT INTO core_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM core_roles r, core_permissions p
WHERE r.name = 'user' AND p.action = 'read' AND p.resource_type IN ('user', 'menu')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign data scopes to roles
INSERT INTO core_role_data_scopes (role_id, data_scope_id, resource_type)
SELECT r.id, ds.id, 'user' FROM core_roles r, core_data_scopes ds
WHERE r.name = 'super_admin' AND ds.name = 'scope_all'
ON CONFLICT (role_id, data_scope_id, resource_type) DO NOTHING;

INSERT INTO core_role_data_scopes (role_id, data_scope_id, resource_type)
SELECT r.id, ds.id, 'user' FROM core_roles r, core_data_scopes ds
WHERE r.name = 'manager' AND ds.name = 'scope_department'
ON CONFLICT (role_id, data_scope_id, resource_type) DO NOTHING;

INSERT INTO core_role_data_scopes (role_id, data_scope_id, resource_type)
SELECT r.id, ds.id, 'user' FROM core_roles r, core_data_scopes ds
WHERE r.name = 'user' AND ds.name = 'scope_self'
ON CONFLICT (role_id, data_scope_id, resource_type) DO NOTHING;

-- Insert Casbin policies for super_admin
INSERT INTO casbin_rule (ptype, v0, v1, v2) VALUES
('p', 'super_admin', '/*', '*'),
('g', 'admin', 'super_admin', '')
ON CONFLICT DO NOTHING;

-- Insert Casbin policies for manager
INSERT INTO casbin_rule (ptype, v0, v1, v2) VALUES
('p', 'manager', '/api/v1/users/*', 'GET'),
('p', 'manager', '/api/v1/users/*', 'POST'),
('p', 'manager', '/api/v1/users/*', 'PUT'),
('p', 'manager', '/api/v1/roles/*', 'GET'),
('p', 'manager', '/api/v1/logs/*', 'GET')
ON CONFLICT DO NOTHING;

-- Insert Casbin policies for user
INSERT INTO casbin_rule (ptype, v0, v1, v2) VALUES
('p', 'user', '/api/v1/auth/*', 'GET'),
('p', 'user', '/api/v1/auth/*', 'POST')
ON CONFLICT DO NOTHING;

