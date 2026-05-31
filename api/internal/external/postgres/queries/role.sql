-- name: RoleSelect :one
SELECT * FROM
    role
WHERE
    id = $1;


-- name: RoleSelectByName :one
SELECT * FROM
    role
WHERE
    name = $1;


-- name: RoleSelectMany :many
SELECT * FROM
    role
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: RoleCount :one
SELECT COUNT(*) FROM role;


-- name: RoleInsert :one
INSERT INTO
    role (name)
VALUES
    ($1)
RETURNING *;


-- name: RoleUpdate :one
UPDATE
    role
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: RoleDelete :execrows
DELETE FROM
    role
WHERE
    id = $1;


-- name: RoleExists :one
SELECT EXISTS(
    SELECT 1 FROM role WHERE id = $1)
AS exists;
