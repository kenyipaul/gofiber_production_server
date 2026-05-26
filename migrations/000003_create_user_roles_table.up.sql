-- File: migrations/000003_create_user_roles_table.up.sql

-- Create user roles junction table
CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role    VARCHAR(20) NOT NULL,
    PRIMARY KEY (user_id, role),
    CONSTRAINT user_roles_role_check CHECK (role IN ('admin', 'manager', 'user', 'guest'))
);

-- Create indexes
CREATE INDEX idx_user_roles_user_id ON user_roles (user_id);
CREATE INDEX idx_user_roles_role ON user_roles (role);

-- Seed default admin user (password: Admin123!@#)
-- This is a placeholder; the actual password hash should be set via seed script
-- INSERT INTO users (id, email, password_hash, first_name, last_name, is_active)
-- VALUES (uuid_generate_v4(), 'admin@example.com', '<hash>', 'Admin', 'User', true);
-- INSERT INTO user_roles (user_id, role) VALUES ((SELECT id FROM users WHERE email = 'admin@example.com'), 'admin');
