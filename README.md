# Academic Blockchain Service

A blockchain-based academic certificate verification system.

## Project Structure

```
academic-blockchain-service/
├── frontend/         # Next.js frontend application
│   ├── app/         # App Router pages
│   ├── components/  # Reusable components
│   └── lib/         # Utility functions
├── backend/         # Go API server
│   ├── cmd/api/     # Application entry point
│   ├── internal/    # Internal packages
│   └── migrations/  # Database migrations
└── docs/           # Project documentation
```

## Setup

### Prerequisites
- Go 1.21 or later
- Node.js 18 or later
- Docker and Docker Compose

### Quick Start (Recommended)
Start the full development environment:
```bash
make dev
```

This will start:
- PostgreSQL database with Docker
- Go backend server on :8080  
- Next.js frontend on :3000

### Alternative: Individual Services

#### Backend Only
```bash
cd backend
./docker-setup.sh    # Setup database
go run cmd/api/main.go
```

#### Frontend Only  
```bash
cd frontend
npm install
npm run dev
```

### Manual Database Setup (Alternative)
If you prefer to use a local PostgreSQL installation:

1. Install PostgreSQL locally
2. Create a PostgreSQL database:
```sql
CREATE DATABASE academic_blockchain;
```

3. Run the migration:
```bash
psql -d academic_blockchain -f migrations/001_create_users_table.sql
```

4. Copy and update the environment file:
```bash
cp .env.example .env
# Edit .env file with your database credentials
```

### Running the Server
```bash
go run cmd/api/main.go
```

The server will start on port 8080 by default.

### Testing the API

#### User Registration
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tokyo University",
    "email": "admin@tokyo-uni.ac.jp", 
    "password": "securepassword123",
    "role": "school"
  }'
```

You can also run the test script:
```bash
cd backend && ./test_register.sh
```

### Testing

#### Backend Tests
```bash
cd backend

# Run all tests
make test

# Run tests with verbose output  
make test-verbose

# Run tests with coverage
make test-coverage

# Generate HTML coverage report
make test-coverage-html

# Run specific tests
make test-auth          # Auth package tests
make test-register      # Register function tests only
```

#### Frontend Development
```bash
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev

# Build for production
npm run build

# Start production server
npm start
```

#### Testing Registration Form
```bash
# Full stack development
./test-frontend.sh  # See instructions

# Or manually:
# Terminal 1: Backend
cd backend && ./docker-setup.sh && go run cmd/api/main.go

# Terminal 2: Frontend  
cd frontend && npm install && npm run dev

# Visit: http://localhost:3000/register
```

### Docker Commands
```bash
# Start PostgreSQL database
docker-compose up -d

# View database logs
docker-compose logs postgres

# Stop the database
docker-compose down

# Stop and remove volumes (⚠️ This will delete all data)
docker-compose down -v

# Connect to PostgreSQL directly
docker-compose exec postgres psql -U user -d academic_blockchain
```

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register a new user (school or student)
- `POST /api/auth/login` - Login user

### Health Check
- `GET /health` - Server health check

## Architecture

The project follows Clean Architecture principles with domain-driven design:

- `cmd/api/` - Application entry point
- `internal/auth/` - Authentication domain
- `internal/user/` - User domain  
- `internal/infrastructure/` - Infrastructure layer (database, routing)
- `migrations/` - Database migrations