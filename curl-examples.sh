#!/bin/bash

# Go User API - cURL Examples
# This script demonstrates how to test the API using cURL

BASE_URL="http://localhost:3000"

echo "========================================="
echo "Go User API - cURL Test Examples"
echo "========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Health Check
echo -e "${BLUE}1. Health Check${NC}"
curl -X GET "$BASE_URL/health" -H "Content-Type: application/json" | json_pp
echo ""
echo ""

# Create User
echo -e "${BLUE}2. Create User - Alice${NC}"
ALICE_RESPONSE=$(curl -s -X POST "$BASE_URL/api/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}')
echo "$ALICE_RESPONSE" | json_pp
ALICE_ID=$(echo "$ALICE_RESPONSE" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
echo ""
echo ""

# Create Another User
echo -e "${BLUE}3. Create User - Bob${NC}"
BOB_RESPONSE=$(curl -s -X POST "$BASE_URL/api/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"1985-12-25"}')
echo "$BOB_RESPONSE" | json_pp
BOB_ID=$(echo "$BOB_RESPONSE" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
echo ""
echo ""

# Get All Users
echo -e "${BLUE}4. Get All Users (Paginated)${NC}"
curl -s -X GET "$BASE_URL/api/users?page=1&page_size=10" \
  -H "Content-Type: application/json" | json_pp
echo ""
echo ""

# Get User by ID
if [ ! -z "$ALICE_ID" ]; then
  echo -e "${BLUE}5. Get User by ID - Alice (ID: $ALICE_ID)${NC}"
  curl -s -X GET "$BASE_URL/api/users/$ALICE_ID" \
    -H "Content-Type: application/json" | json_pp
  echo ""
  echo ""
fi

# Update User
if [ ! -z "$ALICE_ID" ]; then
  echo -e "${BLUE}6. Update User - Alice${NC}"
  curl -s -X PUT "$BASE_URL/api/users/$ALICE_ID" \
    -H "Content-Type: application/json" \
    -d '{"name":"Alice Updated","dob":"1991-03-15"}' | json_pp
  echo ""
  echo ""
fi

# Verify Update
if [ ! -z "$ALICE_ID" ]; then
  echo -e "${BLUE}7. Get Updated User - Alice${NC}"
  curl -s -X GET "$BASE_URL/api/users/$ALICE_ID" \
    -H "Content-Type: application/json" | json_pp
  echo ""
  echo ""
fi

# Delete User
if [ ! -z "$BOB_ID" ]; then
  echo -e "${BLUE}8. Delete User - Bob (ID: $BOB_ID)${NC}"
  curl -i -X DELETE "$BASE_URL/api/users/$BOB_ID" \
    -H "Content-Type: application/json"
  echo ""
  echo ""
fi

# Validation Error Example
echo -e "${BLUE}9. Validation Error - Invalid DOB${NC}"
curl -s -X POST "$BASE_URL/api/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Invalid","dob":"2030-05-10"}' | json_pp
echo ""
echo ""

# Validation Error Example - Missing Field
echo -e "${BLUE}10. Validation Error - Missing Name${NC}"
curl -s -X POST "$BASE_URL/api/users" \
  -H "Content-Type: application/json" \
  -d '{"dob":"1990-05-10"}' | json_pp
echo ""
echo ""

# Final User List
echo -e "${BLUE}11. Final User List${NC}"
curl -s -X GET "$BASE_URL/api/users" \
  -H "Content-Type: application/json" | json_pp
echo ""

echo -e "${GREEN}=========================================${NC}"
echo -e "${GREEN}All examples completed!${NC}"
echo -e "${GREEN}=========================================${NC}"
