# API TESTING GUIDE

Complete guide to test all endpoints of the Go User API.

## Prerequisites

- API running on `http://localhost:3000`
- PostgreSQL database with `users_db` created
- cURL or Postman installed

---

## 1. Health Check

### Using cURL
```bash
curl -X GET http://localhost:3000/health
```

### Expected Response (200 OK)
```json
{
  "status": "healthy",
  "message": "API is running"
}
```

---

## 2. Create User

### Using cURL
```bash
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

### Request Body
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Expected Response (201 Created)
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Validation Rules
- `name`: Required, 2-100 characters
- `dob`: Required, format YYYY-MM-DD, must be a past date

### Error Examples

**Invalid DOB (future date)**
```bash
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"2030-05-10"}'
```

Response (400 Bad Request)
```json
{
  "error": "Validation failed",
  "fields": {
    "dob": "dob must be a valid past date in format YYYY-MM-DD"
  }
}
```

**Missing required field**
```bash
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"dob":"1990-05-10"}'
```

Response (400 Bad Request)
```json
{
  "error": "Validation failed",
  "fields": {
    "name": "name is required"
  }
}
```

---

## 3. Get All Users (Paginated)

### Using cURL
```bash
# Default pagination (page 1, 10 items)
curl -X GET http://localhost:3000/api/users

# Custom pagination
curl -X GET "http://localhost:3000/api/users?page=1&page_size=5"
```

### Query Parameters
- `page`: Page number (default: 1)
- `page_size`: Items per page, max 100 (default: 10)

### Expected Response (200 OK)
```json
{
  "data": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

### Note
- **Age is calculated dynamically** - Always current age
- Returns in descending order by creation date

---

## 4. Get User by ID

### Using cURL
```bash
curl -X GET http://localhost:3000/api/users/1
```

### Expected Response (200 OK)
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### Error: User Not Found
```bash
curl -X GET http://localhost:3000/api/users/999
```

Response (404 Not Found)
```json
{
  "error": "User not found",
  "message": "user not found"
}
```

### Error: Invalid ID
```bash
curl -X GET http://localhost:3000/api/users/invalid
```

Response (400 Bad Request)
```json
{
  "error": "Invalid user ID",
  "message": "User ID must be a valid integer"
}
```

---

## 5. Update User

### Using cURL
```bash
curl -X PUT http://localhost:3000/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

### Request Body (partial update supported)
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Expected Response (200 OK)
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Partial Update Example
Update only name (DOB remains unchanged)
```bash
curl -X PUT http://localhost:3000/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice New Name"}'
```

### Notes
- Both fields are optional
- If field is omitted, existing value is kept
- Validation still applies to provided fields

---

## 6. Delete User

### Using cURL
```bash
curl -X DELETE http://localhost:3000/api/users/1
```

### Expected Response (204 No Content)
```
(Empty body)
```

### Verify Deletion
```bash
curl -X GET http://localhost:3000/api/users/1
```

Should return 404 Not Found

### Error: User Already Deleted
```bash
curl -X DELETE http://localhost:3000/api/users/999
```

Response (404 Not Found)
```json
{
  "error": "User not found",
  "message": "user not found"
}
```

---

## Complete Test Workflow

### 1. Create 3 Users
```bash
# User 1
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'

# User 2
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"1985-12-25"}'

# User 3
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Charlie","dob":"2000-03-15"}'
```

### 2. Get All Users
```bash
curl -X GET http://localhost:3000/api/users
```

### 3. Get Specific User
```bash
curl -X GET http://localhost:3000/api/users/1
```

Observe that age is automatically calculated for 1990-05-10

### 4. Update User
```bash
curl -X PUT http://localhost:3000/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated"}'
```

### 5. Delete User
```bash
curl -X DELETE http://localhost:3000/api/users/3
```

### 6. Verify Deletion
```bash
curl -X GET http://localhost:3000/api/users
```

Now only 2 users should be returned

---

## Testing Age Calculation

### Create user with known DOB
```bash
# Born May 10, 1990 (if current date is 2025, age should be 34 or 35 depending on current date)
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Age Test","dob":"1990-05-10"}'
```

### Get user and verify age
```bash
curl -X GET http://localhost:3000/api/users/1
```

Age should match current date calculation:
- Age = 2025 - 1990 = 35
- If current date is before May 10 → Age = 34
- If current date is May 10 or after → Age = 35

---

## Testing Pagination

### Create multiple users
```bash
for i in {1..15}; do
  curl -X POST http://localhost:3000/api/users \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"User$i\",\"dob\":\"199$((i%9))-0$((i%9+1))-$((i%27+1))\"}"
done
```

### Test pagination
```bash
# Page 1, 10 items
curl -X GET "http://localhost:3000/api/users?page=1&page_size=10"

# Page 2, 5 items
curl -X GET "http://localhost:3000/api/users?page=2&page_size=5"

# Last page
curl -X GET "http://localhost:3000/api/users?page=2&page_size=10"
```

Verify:
- `total` = total number of users
- `page` = current page
- `page_size` = items per page
- `total_pages` = calculated total pages
- `data` array has correct number of items

---

## Testing Error Scenarios

### Invalid JSON
```bash
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d 'invalid json'
```

### Wrong HTTP Method
```bash
curl -X POST http://localhost:3000/api/users/1
```

### Non-existent Endpoint
```bash
curl -X GET http://localhost:3000/api/invalid
```

### Invalid Parameters
```bash
curl -X PUT http://localhost:3000/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"x"}'  # Too short
```

---

## Using Postman

1. **Import Collection**: `postman_collection.json`
2. **Set Variable**: `baseUrl = http://localhost:3000`
3. **Run Requests**: Click through each endpoint
4. **Verify**: Check response status and body

---

## Request Headers

Standard headers for all requests:
```
Content-Type: application/json
```

Response headers include:
```
X-Request-ID: <unique-id>
```

---

## Response Status Codes

| Code | Meaning | Example |
|------|---------|---------|
| 200 | OK | GET user successful |
| 201 | Created | POST user successful |
| 204 | No Content | DELETE successful |
| 400 | Bad Request | Invalid input |
| 404 | Not Found | User doesn't exist |
| 500 | Server Error | Database error |

---

## Logging

Check the server logs to see:
- Request received (with request ID)
- Request completed (with duration)
- Any errors or warnings

Example log output:
```
{"level":"info","ts":1234567890.123,"msg":"incoming request","request_id":"abc-123","method":"GET","path":"/api/users","ip":"127.0.0.1"}
{"level":"info","ts":1234567890.234,"msg":"request completed","request_id":"abc-123","method":"GET","path":"/api/users","status":200,"duration":"15ms"}
```

---

## Troubleshooting

### Connection Refused
- Ensure API is running: `go run cmd/server/main.go`
- Check PORT in `.env` (default `:3000`)

### Database Error
- Ensure PostgreSQL is running
- Verify `users_db` exists
- Check DATABASE_URL in `.env`

### Port Already in Use
- Change PORT in `.env`
- Or kill process on port 3000

### Invalid Request ID
- API should auto-generate `X-Request-ID` header
- Or provide your own: `curl -H "X-Request-ID: my-id"`

---

**Happy Testing!** 🚀

