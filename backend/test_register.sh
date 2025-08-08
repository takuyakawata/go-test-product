#!/bin/bash

# Test script for user registration endpoint
echo "Testing user registration endpoint..."

# Test 1: Register a school
echo "Test 1: Register a school"
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tokyo University",
    "email": "admin@tokyo-uni.ac.jp",
    "password": "securepassword123",
    "role": "school"
  }' | jq '.'

echo -e "\n---\n"

# Test 2: Register a student
echo "Test 2: Register a student"
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Yamada Taro",
    "email": "yamada@student.tokyo-uni.ac.jp",
    "password": "studentpass123",
    "role": "student"
  }' | jq '.'

echo -e "\n---\n"

# Test 3: Try to register with existing email (should fail)
echo "Test 3: Try duplicate email (should fail)"
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Another User",
    "email": "admin@tokyo-uni.ac.jp",
    "password": "anotherpass123",
    "role": "student"
  }' | jq '.'

echo -e "\n---\n"

# Test 4: Invalid role (should fail)
echo "Test 4: Invalid role (should fail)"
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Invalid User",
    "email": "invalid@example.com",
    "password": "password123",
    "role": "invalid_role"
  }' | jq '.'