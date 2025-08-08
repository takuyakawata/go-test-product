#!/bin/bash

# Frontend test script
echo "🎨 Testing Frontend Registration Form..."

echo "Step 1: Installing frontend dependencies..."
cd frontend
npm install

echo "Step 2: Building frontend..."
npm run build

echo "Step 3: Starting development servers..."
echo "Please run these commands in separate terminals:"
echo ""
echo "Terminal 1 (Backend):"
echo "  cd backend && ./docker-setup.sh && go run cmd/api/main.go"
echo ""
echo "Terminal 2 (Frontend):"
echo "  cd frontend && npm run dev"
echo ""
echo "Then visit: http://localhost:3000/register"
echo ""
echo "Test cases to try:"
echo "1. Valid school registration:"
echo "   - Name: Tokyo University"
echo "   - Email: admin@tokyo-uni.ac.jp"
echo "   - Password: securepassword123"
echo "   - Role: 学校"
echo ""
echo "2. Valid student registration:"
echo "   - Name: 山田太郎"
echo "   - Email: yamada@student.tokyo-uni.ac.jp"
echo "   - Password: studentpass123"
echo "   - Role: 生徒"
echo ""
echo "3. Error cases to test:"
echo "   - Empty fields"
echo "   - Invalid email format"
echo "   - Password less than 6 characters"
echo "   - Duplicate email (try registering the same email twice)"