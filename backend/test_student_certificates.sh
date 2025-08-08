#!/bin/bash

# Test script for student certificate endpoints
echo "Testing student certificate management endpoints..."

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}$1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Step 1: Register a school user
print_status "Step 1: Registering a school user"
SCHOOL_RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tokyo University",
    "email": "admin@tokyo-uni.ac.jp",
    "password": "securepassword123",
    "role": "school"
  }')

echo "School Register Response: $SCHOOL_RESPONSE"

# Step 2: Register a student user  
print_status "Step 2: Registering a student user"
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
    print_error "Failed to register student"
    exit 1
fi

print_success "Student ID: $STUDENT_ID"

# Step 3: Login school user and create certificates
print_status "Step 3: School login and certificate creation"
SCHOOL_LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@tokyo-uni.ac.jp",
    "password": "securepassword123"
  }')

echo "School Login Response: $SCHOOL_LOGIN_RESPONSE"
SCHOOL_TOKEN=$(echo $SCHOOL_LOGIN_RESPONSE | jq -r '.token')

if [ "$SCHOOL_TOKEN" == "null" ] || [ -z "$SCHOOL_TOKEN" ]; then
    print_error "Failed to get school token"
    exit 1
fi

print_success "Got school token: ${SCHOOL_TOKEN:0:50}..."

# Step 4: Create certificates for the student
print_status "Step 4: Creating certificates for student"

# Create diploma certificate
DIPLOMA_RESPONSE=$(curl -s -X POST http://localhost:8080/api/certificates \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $SCHOOL_TOKEN" \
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
  }')

echo "Diploma Certificate Response: $DIPLOMA_RESPONSE"
DIPLOMA_ID=$(echo $DIPLOMA_RESPONSE | jq -r '.id')

# Create transcript certificate  
TRANSCRIPT_RESPONSE=$(curl -s -X POST http://localhost:8080/api/certificates \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $SCHOOL_TOKEN" \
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
  }')

echo "Transcript Certificate Response: $TRANSCRIPT_RESPONSE"
TRANSCRIPT_ID=$(echo $TRANSCRIPT_RESPONSE | jq -r '.id')

# Step 5: Login as student
print_status "Step 5: Student login"
STUDENT_LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "yamada@student.tokyo-uni.ac.jp",
    "password": "studentpass123"
  }')

echo "Student Login Response: $STUDENT_LOGIN_RESPONSE"
STUDENT_TOKEN=$(echo $STUDENT_LOGIN_RESPONSE | jq -r '.token')

if [ "$STUDENT_TOKEN" == "null" ] || [ -z "$STUDENT_TOKEN" ]; then
    print_error "Failed to get student token"
    exit 1
fi

print_success "Got student token: ${STUDENT_TOKEN:0:50}..."

echo -e "\n---\n"

# Test 1: Get student's certificates list
print_status "Test 1: Get student's certificates list"
curl -X GET http://localhost:8080/api/student/certificates \
  -H "Authorization: Bearer $STUDENT_TOKEN" | jq '.'

echo -e "\n---\n"

# Test 2: Get specific certificate detail (diploma)
print_status "Test 2: Get diploma certificate detail"
curl -X GET http://localhost:8080/api/student/certificates/$DIPLOMA_ID \
  -H "Authorization: Bearer $STUDENT_TOKEN" | jq '.'

echo -e "\n---\n"

# Test 3: Get specific certificate detail (transcript)
print_status "Test 3: Get transcript certificate detail"
curl -X GET http://localhost:8080/api/student/certificates/$TRANSCRIPT_ID \
  -H "Authorization: Bearer $STUDENT_TOKEN" | jq '.'

echo -e "\n---\n"

# Test 4: Try to access certificate without authentication (should fail)
print_status "Test 4: Try to access certificates without token (should fail)"
curl -X GET http://localhost:8080/api/student/certificates | jq '.'

echo -e "\n---\n"

# Test 5: Try to access with school token (should fail)
print_status "Test 5: Try to access student endpoint with school token (should fail)"
curl -X GET http://localhost:8080/api/student/certificates \
  -H "Authorization: Bearer $SCHOOL_TOKEN" | jq '.'

echo -e "\n---\n"

# Test 6: Try to access non-existent certificate
print_status "Test 6: Try to access non-existent certificate (should fail)"
FAKE_UUID="12345678-1234-1234-1234-123456789012"
curl -X GET http://localhost:8080/api/student/certificates/$FAKE_UUID \
  -H "Authorization: Bearer $STUDENT_TOKEN" | jq '.'

echo -e "\n---\n"

print_success "Student certificate tests completed!"
echo ""
echo "💡 Notes:"
echo "  - Students can only access their own certificates"
echo "  - Authentication is required for all student endpoints" 
echo "  - Role-based access control prevents schools from accessing student endpoints"
echo "  - Ownership verification ensures students can't access other students' certificates"