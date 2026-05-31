-- name: ProjectSelect :one
SELECT * FROM
    project
WHERE
    id = $1;


-- name: ProjectSelectByName :one
SELECT * FROM
    project
WHERE
    name = $1;


-- name: ProjectSelectMany :many
SELECT * FROM
    project
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: ProjectCount :one
SELECT COUNT(*) FROM project;


-- name: ProjectInsert :one
INSERT INTO
    project (name)
VALUES (
    $1
) RETURNING *;


-- name: ProjectUpdate :one
UPDATE
    project
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: ProjectDelete :execrows
DELETE FROM
    project
WHERE
    id = $1;


-- name: ProjectExists :one
SELECT EXISTS(
    SELECT 1 FROM project WHERE id = $1)
AS exists;
