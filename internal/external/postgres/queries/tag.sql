-- name: EmployeeTagSelect :one
SELECT
    *
FROM
    t_tag
WHERE
    id = $1;


-- name: EmployeeTagSelectByName :one
SELECT
    *
FROM
    t_tag
WHERE
    name = $1;


-- name: EmployeeTagSelectMany :many
SELECT
    *
FROM
    t_tag
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: EmployeeTagCount :one
SELECT COUNT(*) FROM t_tag;


-- name: EmployeeTagInsert :one
INSERT INTO
    t_tag (name)
VALUES
    ($1)
RETURNING *;


-- name: EmployeeTagUpdate :one
UPDATE
    t_tag
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeTagDelete :execrows
DELETE FROM
    t_tag
WHERE
    id = $1;


-- name: EmployeeTagExists :one
SELECT EXISTS(
    SELECT 1 FROM t_tag WHERE id = $1)
AS exists;
