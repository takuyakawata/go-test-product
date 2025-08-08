#!/bin/bash

# Test script to verify Docker setup works correctly

set -e

echo "🧪 Testing Docker setup..."

# Clean up any existing containers
echo "Cleaning up existing containers..."
docker-compose down -v >/dev/null 2>&1 || true

# Test docker-compose.yml validity
echo "✓ Validating docker-compose.yml..."
docker-compose config >/dev/null

# Start PostgreSQL
echo "✓ Starting PostgreSQL container..."
docker-compose up -d

# Wait for PostgreSQL to be ready
echo "✓ Waiting for PostgreSQL to be ready..."
timeout=30
count=0
until docker-compose exec postgres pg_isready -U user -d academic_blockchain >/dev/null 2>&1; do
  if [ $count -gt $timeout ]; then
    echo "❌ PostgreSQL failed to start within ${timeout} seconds"
    docker-compose logs postgres
    exit 1
  fi
  echo "  Waiting... (${count}/${timeout})"
  sleep 1
  count=$((count + 1))
done

echo "✓ PostgreSQL is ready!"

# Test database connection
echo "✓ Testing database connection..."
docker-compose exec postgres psql -U user -d academic_blockchain -c "SELECT version();" >/dev/null

# Run migrations
echo "✓ Running database migrations..."
docker-compose exec postgres psql -U user -d academic_blockchain -c "
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE users DROP CONSTRAINT IF EXISTS check_role;
ALTER TABLE users ADD CONSTRAINT check_role CHECK (role IN ('school', 'student'));

DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_role;
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
" >/dev/null

# Test table creation
echo "✓ Verifying table creation..."
result=$(docker-compose exec postgres psql -U user -d academic_blockchain -t -c "SELECT count(*) FROM information_schema.tables WHERE table_name = 'users';")
if [[ "$result" =~ "1" ]]; then
  echo "  ✓ Users table created successfully"
else
  echo "  ❌ Users table not found"
  exit 1
fi

# Test Go application build
echo "✓ Testing Go application build..."
go build ./cmd/api >/dev/null

echo ""
echo "🎉 All tests passed! Docker setup is working correctly."
echo ""
echo "Next steps:"
echo "  1. Start the API server: go run cmd/api/main.go"
echo "  2. Test the registration endpoint: ./test_register.sh"
echo "  3. Stop the database when done: docker-compose down"

# Clean up test
docker-compose down >/dev/null
echo ""
echo "✓ Test cleanup completed."