-- name: RegisterUser :one
INSERT INTO users (
    fullName,
    email,
    phone,
    avatarUrl,
    status,
    firstSetupCompleted,
    password,
    createdAt,
    updatedAt
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetUserByIdentifier :one
SELECT * FROM users
WHERE email = $1 OR phone = $1
LIMIT 1;