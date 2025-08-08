#!/bin/bash

# Test script for certificate management endpoints
echo "Testing certificate management endpoints..."

# First, register a school user
echo "Step 1: Registering a school user"
REGISTER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tokyo University",
    "email": "admin@tokyo-uni.ac.jp",
    "password": "securepassword123",
    "role": "school"
  }')

echo "Register Response: $REGISTER_RESPONSE"

# Login to get JWT token
echo -e "\nStep 2: Logging in to get JWT token"
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@tokyo-uni.ac.jp",
    "password": "securepassword123"
  }')

echo "Login Response: $LOGIN_RESPONSE"

# Extract token (requires jq)
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.token')
USER_ID=$(echo $LOGIN_RESPONSE | jq -r '.user.id')

if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
    echo "❌ Failed to get token. Please make sure the user is registered and credentials are correct."
    exit 1
fi

echo "✅ Got token: ${TOKEN:0:50}..."

# Register a student user (for certificate owner)
echo -e "\nStep 3: Registering a student user"
STUDENT_RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Yamada Taro",
    "email": "yamada@student.tokyo-uni.ac.jp",
    "password": "studentpass123",
    "role": "student"
  }')

echo "Student Register Response: $STUDENT_RESPONSE"
STUDENT_ID=$(echo $STUDENT_RESPONSE | jq -r '.id')

if [ "$STUDENT_ID" == "null" ] || [ -z "$STUDENT_ID" ]; then
    echo "❌ Failed to register student"
    exit 1
fi

echo "✅ Student ID: $STUDENT_ID"

# Test 1: Create a certificate (school role required)
echo -e "\n---\nTest 1: Create a certificate"
curl -X POST http://localhost:8080/api/certificates \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "owner_id": "'$STUDENT_ID'",
    "type": "diploma",
    "content": {
      "degree": "Bachelor of Computer Science",
      "major": "Computer Science",
      "gpa": 3.8,
      "graduation_date": "2024-03-31",
      "honors": "Magna Cum Laude"
    }
  }' | jq '.'

echo -e "\n---\n"

# Test 2: Create another certificate
echo "Test 2: Create another certificate (transcript)"
curl -X POST http://localhost:8080/api/certificates \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "owner_id": "'$STUDENT_ID'",
    "type": "transcript",
    "content": {
      "semester": "Fall 2023",
      "courses": [
        {"name": "Advanced Algorithms", "grade": "A", "credits": 3},
        {"name": "Database Systems", "grade": "A-", "credits": 3},
        {"name": "Software Engineering", "grade": "B+", "credits": 3}
      ],
      "semester_gpa": 3.7
    }
  }' | jq '.'

echo -e "\n---\n"

# Test 3: Get certificates issued by the authenticated school
echo "Test 3: Get certificates issued by authenticated school"
curl -X GET http://localhost:8080/api/certificates \
  -H "Authorization: Bearer $TOKEN" | jq '.'

echo -e "\n---\n"

# Test 4: Try to create certificate without authentication (should fail)
echo "Test 4: Try to create certificate without token (should fail)"
curl -X POST http://localhost:8080/api/certificates \
  -H "Content-Type: application/json" \
  -d '{
    "owner_id": "'$STUDENT_ID'",
    "type": "test",
    "content": {"test": "data"}
  }' | jq '.'

echo -e "\n---\n"

# Test 5: Try to get certificates without authentication (should fail)
echo "Test 5: Try to get certificates without token (should fail)"
curl -X GET http://localhost:8080/api/certificates | jq '.'

echo -e "\n---\n"

echo "✅ Certificate tests completed!"
echo ""
echo "💡 Notes:"
echo "  - All certificate operations require JWT authentication"
echo "  - Only school users can create and list their certificates"
echo "  - Certificates are linked to blockchain via mock transaction IDs"
echo "  - Check the database to see the stored certificate data"