# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a blockchain-based academic certificate verification system (ブロックチェーン成績証明システム) designed to provide tamper-proof digital certificates. The project architecture is documented in Japanese and includes:

- **Frontend**: Next.js with TypeScript, shadcn/ui components
- **Backend**: Go with Echo framework and PostgreSQL  
- **Blockchain**: Custom Go blockchain using BadgerDB
- **Deployment**: Vercel (frontend/API), Render (blockchain/DB)

## Current State

The user registration functionality has been implemented. The project includes:

- Go backend with Echo framework
- PostgreSQL database integration
- User registration endpoint with validation
- Clean Architecture with domain-driven design
- Password hashing with bcrypt

## Architecture Documentation

Key documentation files (all in Japanese):
- `docs/setting.md` - Project overview, tech stack, and user requirements
- `docs/domain.md` - Domain model definitions (User, Certificate, Blockchain Transaction)
- `docs/dir.md` - Recommended project folder structure
- `docs/db.md` - PostgreSQL database schema design
- `docs/usecase-api.md` - Use cases and API endpoint specifications

## Frontend Coding Standards

**IMPORTANT**: All frontend implementation must follow the rules defined in:
- `docs/frontend-coding-rules.md` - Comprehensive frontend coding standards and design principles

Key requirements:
- **Component Architecture**: Strict separation of Server/Client components
- **Form Management**: Use react-hook-form + zod (not useState)
- **UI Components**: Use shadcn/ui, avoid raw HTML tags
- **API Logic**: Abstract to lib/services/ directory
- **Type Safety**: Strict TypeScript typing, no any types
- **User Feedback**: Loading states, Toast notifications, accessibility

## Project Structure

Reorganized following docs/dir.md specifications:
```
academic-blockchain-service/
├── frontend/                   # Next.js frontend
│   ├── app/                    # App Router pages
│   │   ├── dashboard/          # Dashboard page
│   │   ├── login/              # Login page
│   │   ├── register/           # Registration page
│   │   ├── verify/[id]/        # Certificate verification
│   │   ├── layout.tsx          # Root layout
│   │   └── page.tsx            # Home page
│   ├── components/             # React components
│   │   ├── ui/                 # shadcn/ui components
│   │   └── shared/             # Shared components
│   ├── lib/                    # Utility functions
│   ├── hooks/                  # Custom React hooks
│   ├── types/                  # TypeScript types
│   └── package.json
├── backend/                    # Go API server
│   ├── cmd/api/                # Application entry point
│   │   └── main.go
│   ├── internal/
│   │   ├── auth/               # Authentication domain
│   │   ├── user/               # User domain
│   │   └── infrastructure/     # Infrastructure layer
│   ├── migrations/             # Database migrations
│   ├── go.mod
│   └── Makefile
└── docs/                      # Documentation
```

## Domain Model

The system has three core domains:
1. **Users** - Schools (certificate issuers) and Students (certificate owners)
2. **Certificates** - Academic records with blockchain transaction references
3. **Blockchain Transactions** - Immutable proofs stored on custom blockchain

## Development Commands

### Quick Start
- `make dev` - Start full development environment (database + backend + frontend)
- `make frontend-dev` - Start only frontend development server
- `make backend-dev` - Start only backend development server
- `make docker-db-only` - Start only PostgreSQL database

### Docker Commands  
- `make up` - Start all services with Docker Compose
- `make down` - Stop all Docker services
- `make build` - Build all Docker images

### Backend Commands (from backend/ directory)
- `go run cmd/api/main.go` - Start the API server
- `go build ./cmd/api` - Build the application  
- `make test` - Run all unit tests
- `make test-coverage` - Run tests with coverage information
- `./docker-setup.sh` - Start PostgreSQL with Docker and run migrations
- `./test_register.sh` - Test user registration endpoint

### Frontend Commands (from frontend/ directory)
- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm install` - Install dependencies

**Before implementing frontend features, always reference:**
- `docs/frontend-coding-rules.md` - Mandatory coding standards
- Use react-hook-form + zod for forms
- Abstract API calls to lib/services/
- Maintain strict TypeScript typing

### Maintenance Commands
- `make clean` - Clean up build artifacts and Docker volumes
- `make logs` - View Docker logs
- `make install` - Install all dependencies

## API Endpoints

### Implemented
- `POST /api/auth/register` - User registration (school or student)
- `POST /api/auth/login` - User authentication
- `GET /health` - Health check

### Planned  
- `POST /api/certificates` - Certificate issuance (schools only)
- `GET /api/certificates/my` - Student's certificates
- `GET /api/certificates/:id` - Public certificate verification

## User Registration Flow

### Backend Flow
1. Client sends POST request to `/api/auth/register` with user data
2. Server validates request format and constraints
3. Server checks if email already exists in database
4. Password is hashed using bcrypt
5. New user record is created with UUID
6. User data (excluding password) is returned in response

### Frontend Implementation
- **Server Component**: `app/register/page.tsx` (no "use client")
- **Client Component**: `components/auth/RegisterForm.tsx` (with "use client")
- **Form Management**: Uses useState (should migrate to react-hook-form + zod)
- **UI Components**: shadcn/ui Card, Input, Button, Select, Alert
- **API Integration**: Direct fetch (should migrate to lib/services/)

**Note**: Current implementation predates `docs/frontend-coding-rules.md` and should be refactored to comply with the coding standards.

## Development Guidelines

Always follow the documentation in `docs/` directory:
- Backend: Follow Clean Architecture patterns
- Frontend: **Strictly adhere to `docs/frontend-coding-rules.md`**
- Database: Follow schema in `docs/db.md`
- API: Follow specifications in `docs/usecase-api.md`