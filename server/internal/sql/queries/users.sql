-- name: CreateUser :one
INSERT INTO users (id, username, email, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ExistsByUsernameOrEmail :one
SELECT 
    EXISTS(
        SELECT 1 FROM users u 
        WHERE u.username = ?
    ) AS username_exists,
    EXISTS(
        SELECT 1 FROM users u 
        WHERE u.email = ?
    ) AS email_exists;

-- name: ExistsByUsernameOrEmailExcludeSelf :one
SELECT 
    EXISTS(
        SELECT 1 FROM users u 
        WHERE u.username = sqlc.arg('username') AND u.id != sqlc.arg('id')
    ) AS username_exists,
    EXISTS(
        SELECT 1 FROM users u 
        WHERE u.email = sqlc.arg('email') AND u.id != sqlc.arg('id')
    ) AS email_exists;

-- name: GetUserById :one
SELECT * FROM users WHERE id = ?;

-- name: UpdateUser :one
UPDATE users 
SET username = ?, email = ?, updated_at = ? 
WHERE id = ? 
RETURNING *;

-- name: DeleteUser :one
DELETE FROM users
WHERE id = ?
RETURNING *;

-- name: GetAllUsers :many
SELECT * FROM users;