#!/bin/bash

# API Tests using curl
# Make sure the server is running on PORT=8080 before executing these tests

BASE_URL="http://localhost:8080/api/v1"

echo "======================================"
echo "API Tests for Login Feature"
echo "======================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print test result
print_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✓ PASSED${NC}: $2"
    else
        echo -e "${RED}✗ FAILED${NC}: $2"
    fi
}

# Test counter
TEST_COUNT=0
PASSED_COUNT=0

# Function to run test
run_test() {
    TEST_COUNT=$((TEST_COUNT + 1))
    echo -e "\n${YELLOW}Test $TEST_COUNT: $1${NC}"
    echo "$2"
    eval "$2"
    if [ $? -eq 0 ]; then
        PASSED_COUNT=$((PASSED_COUNT + 1))
        print_result 0 "$1"
    else
        print_result 1 "$1"
    fi
}

echo "======================================"
echo "Prerequisites"
echo "======================================"

# Check if server is running
echo -e "\nChecking if server is running..."
curl -s "$BASE_URL/../health" > /dev/null
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Server is running${NC}"
else
    echo -e "${RED}✗ Server is not running${NC}"
    echo "Please start the server first: go run main.go"
    exit 1
fi

echo ""
echo "======================================"
echo "Registration Tests"
echo "======================================"

# Test 1: Register with valid data
run_test "Register with valid username and password" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser01\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@12345\"
    }' | grep -q 'registration successful'"

# Test 2: Register with password mismatch
run_test "Register with password confirmation mismatch" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser02\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@54321\"
    }' | grep -q 'password confirmation does not match'"

# Test 3: Register with username too short
run_test "Register with username too short (less than 5 chars)" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"usr\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@12345\"
    }' | grep -q 'username must be at least 5 characters long'"

# Test 4: Register with username too long
run_test "Register with username too long (more than 10 chars)" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"verylongusername\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@12345\"
    }' | grep -q 'username must be at most 10 characters long'"

# Test 5: Register with password too short
run_test "Register with password too short (less than 10 chars)" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser05\",
        \"password\": \"Short1!\",
        \"password_confirmation\": \"Short1!\"
    }' | grep -q 'password must be at least 10 characters long'"

# Test 6: Register with password too long
run_test "Register with password too long (more than 20 chars)" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser06\",
        \"password\": \"ThisPasswordIsWayTooLong123!\",
        \"password_confirmation\": \"ThisPasswordIsWayTooLong123!\"
    }' | grep -q 'password must be at most 20 characters long'"

# Test 7: Register with password without uppercase
run_test "Register with password without uppercase letter" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser07\",
        \"password\": \"lowercase1!\",
        \"password_confirmation\": \"lowercase1!\"
    }' | grep -q 'password must contain at least one uppercase letter'"

# Test 8: Register with password without number
run_test "Register with password without number" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser08\",
        \"password\": \"NoNumberHere!\",
        \"password_confirmation\": \"NoNumberHere!\"
    }' | grep -q 'password must contain at least one number'"

# Test 9: Register with password without special character
run_test "Register with password without special character" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser09\",
        \"password\": \"NoSpecialChar123\",
        \"password_confirmation\": \"NoSpecialChar123\"
    }' | grep -q 'password must contain at least one special character'"

# Test 10: Register duplicate username
run_test "Register with duplicate username" \
    "curl -s -X POST '$BASE_URL/register' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser01\",
        \"password\": \"Another@123\",
        \"password_confirmation\": \"Another@123\"
    }' | grep -q 'username already exists'"

echo ""
echo "======================================"
echo "Login Tests"
echo "======================================"

# Test 11: Login with valid credentials
run_test "Login with valid credentials" \
    "curl -s -X POST '$BASE_URL/login' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser01\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@12345\"
    }' | grep -q 'token'"

# Test 12: Login with non-existent username
run_test "Login with non-existent username" \
    "curl -s -X POST '$BASE_URL/login' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"nonexistent\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@12345\"
    }' | grep -q 'username not found, please register first'"

# Test 13: Login with wrong password
run_test "Login with wrong password" \
    "curl -s -X POST '$BASE_URL/login' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser01\",
        \"password\": \"Wrong@12345\",
        \"password_confirmation\": \"Wrong@12345\"
    }' | grep -q 'invalid credentials'"

# Test 14: Login with password mismatch
run_test "Login with password confirmation mismatch" \
    "curl -s -X POST '$BASE_URL/login' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser01\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Different@123\"
    }' | grep -q 'password confirmation does not match'"

# Test 15: Login with invalid username (too short)
run_test "Login with invalid username (too short)" \
    "curl -s -X POST '$BASE_URL/login' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"usr\",
        \"password\": \"Test@12345\",
        \"password_confirmation\": \"Test@12345\"
    }' | grep -q 'username must be at least 5 characters long'"

# Test 16: Login with invalid password (no uppercase)
run_test "Login with invalid password (no uppercase)" \
    "curl -s -X POST '$BASE_URL/login' \
    -H 'Content-Type: application/json' \
    -d '{
        \"username\": \"testuser01\",
        \"password\": \"lowercase1!\",
        \"password_confirmation\": \"lowercase1!\"
    }' | grep -q 'password must contain at least one uppercase letter'"

echo ""
echo "======================================"
echo "Test Summary"
echo "======================================"
echo -e "Total Tests: $TEST_COUNT"
echo -e "${GREEN}Passed: $PASSED_COUNT${NC}"
echo -e "${RED}Failed: $((TEST_COUNT - PASSED_COUNT))${NC}"
echo ""

if [ $PASSED_COUNT -eq $TEST_COUNT ]; then
    echo -e "${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed!${NC}"
    exit 1
fi
