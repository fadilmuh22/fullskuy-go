-- name: GetPost :one
SELECT
  *
FROM
  posts
WHERE
  id = ?
LIMIT
  1;

-- name: GetPostWithUser :one
SELECT 
  sqlc.embed(p),
  sqlc.embed(u)
FROM
  posts p
JOIN 
  users u ON p.user_id = u.id
WHERE 
  p.id = ?;

-- name: ListPosts :many
SELECT
  *
FROM
  posts
ORDER BY
  name;

-- name: GetPostsWithUser :many
SELECT 
  sqlc.embed(p),
  sqlc.embed(u)
FROM
  posts p
JOIN 
  users u ON p.user_id = u.id
ORDER BY
  name;

-- name: CreatePost :one
INSERT INTO
  posts (id, title, name, description, user_id)
VALUES
  (?, ?, ?, ?, ?) RETURNING *;

-- name: UpdatePost :one
UPDATE posts
set
  title = ?,
  name = ?,
  description = ?
WHERE
  id = ? RETURNING *;

-- name: DeletePost :exec
DELETE FROM posts
WHERE
  id = ?;

-- name: GetUser :one
SELECT
  *
FROM
  users
WHERE
  id = ?
LIMIT
  1;

-- name: GetUserByEmail :one
SELECT
  *
FROM
  users
WHERE
  email = ?
LIMIT
  1;

-- name: ListUsers :many
SELECT
  *
FROM
  users
ORDER BY
  name;

-- name: CreateUser :one
INSERT INTO
  users (id, name, email, password, is_admin)
VALUES
  (?, ?, ?, ?, ?) RETURNING *;

-- name: UpdateUser :one
UPDATE users
set
  name = ?,
  email = ?,
  password = ?,
  is_admin = ?
WHERE
  id = ? RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE
  id = ?;

