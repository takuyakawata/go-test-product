-- Create users table based on the database design in docs/db.md

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Add check constraint to ensure role is either 'school' or 'student'
ALTER TABLE users ADD CONSTRAINT check_role CHECK (role IN ('school', 'student'));

-- Add index on email for faster lookups
CREATE INDEX idx_users_email ON users(email);

-- Add index on role for filtering
CREATE INDEX idx_users_role ON users(role);