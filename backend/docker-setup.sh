#!/bin/bash

# Docker setup script for PostgreSQL database

set -e

echo "🐳 Setting up PostgreSQL database with Docker..."

# Start PostgreSQL container
echo "Starting PostgreSQL container..."
docker-compose up -d

# Wait for PostgreSQL to be ready
echo "Waiting for PostgreSQL to be ready..."
until docker-compose exec postgres pg_isready -U user -d academic_blockchain; do
  echo "PostgreSQL is not ready yet, waiting..."
  sleep 2
done

echo "✅ PostgreSQL is ready!"

# Run database migrations
echo "Running database migrations..."
docker-compose exec postgres psql -U user -d academic_blockchain << 'EOF'
-- Migration 001: Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Add check constraint to ensure role is either 'school' or 'student'
ALTER TABLE users DROP CONSTRAINT IF EXISTS check_role;
ALTER TABLE users ADD CONSTRAINT check_role CHECK (role IN ('school', 'student'));

-- Add indexes for users table
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_role;
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);

-- Migration 002: Create certificates table
CREATE TABLE IF NOT EXISTS certificates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    issuer_id UUID NOT NULL REFERENCES users(id),
    owner_id UUID NOT NULL REFERENCES users(id),
    type VARCHAR(100) NOT NULL,
    content JSONB NOT NULL,
    issued_at DATE NOT NULL,
    blockchain_tx_id VARCHAR(255) NOT NULL UNIQUE,
    block_height BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Add indexes for certificates table
DROP INDEX IF EXISTS idx_certificates_issuer_id;
DROP INDEX IF EXISTS idx_certificates_owner_id;
DROP INDEX IF EXISTS idx_certificates_blockchain_tx_id;
DROP INDEX IF EXISTS idx_certificates_created_at;
CREATE INDEX idx_certificates_issuer_id ON certificates(issuer_id);
CREATE INDEX idx_certificates_owner_id ON certificates(owner_id);
CREATE INDEX idx_certificates_blockchain_tx_id ON certificates(blockchain_tx_id);
CREATE INDEX idx_certificates_created_at ON certificates(created_at);
EOF

echo "✅ Database migrations completed!"
echo ""
echo "🚀 Database is ready! You can now:"
echo "  - Run 'go run cmd/api/main.go' to start the API server"
echo "  - Test the API with './test_register.sh'"
echo "  - View database logs with 'docker-compose logs postgres'"
echo "  - Stop the database with 'docker-compose down'"