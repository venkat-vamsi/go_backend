-- name: CreateUser :one
INSERT INTO users (name, dob)
VALUES ($1, $2)
RETURNING id, name, dob, created_at, updated_at;

-- name: GetUserByID :one
SELECT id, name, dob, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetAllUsers :many
SELECT id, name, dob, created_at, updated_at
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*) as total
FROM users;

-- name: UpdateUser :one
UPDATE users
SET name = $1, dob = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $3
RETURNING id, name, dob, created_at, updated_at;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: GetUserByName :many
SELECT id, name, dob, created_at, updated_at
FROM users
WHERE LOWER(name) LIKE LOWER($1)
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
