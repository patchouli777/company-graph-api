-- name: RoleSelect :one
SELECT * FROM
    t_role
WHERE
    id = $1;


-- name: RoleSelectByName :one
SELECT * FROM
    t_role
WHERE
    name = $1;


-- name: RoleSelectMany :many
SELECT * FROM
    t_role
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: RoleCount :one
SELECT COUNT(*) FROM t_role;


-- name: RoleInsert :one
INSERT INTO
    t_role (name)
VALUES
    ($1)
RETURNING *;


-- name: RoleUpdate :one
UPDATE
    t_role
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: RoleDelete :execrows
DELETE FROM
    t_role
WHERE
    id = $1;


-- name: RoleExists :one
SELECT EXISTS(
    SELECT 1 FROM t_role WHERE id = $1)
AS exists;
