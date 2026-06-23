-- name: RelationSelect :one
SELECT
    *
FROM
    t_relation
WHERE
    id = $1;


-- name: RelationSelectByName :one
SELECT
    *
FROM
    t_relation
WHERE
    name = $1;


-- name: RelationSelectMany :many
SELECT
    *
FROM
    t_relation
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: RelationCount :one
SELECT COUNT(*) FROM t_relation;


-- name: RelationInsert :one
INSERT INTO
    t_relation (name)
VALUES
    ($1)
RETURNING *;


-- name: RelationUpdate :one
UPDATE
    t_relation
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: RelationDelete :execrows
DELETE FROM
    t_relation
WHERE
    id = $1;


-- name: RelationExists :one
SELECT EXISTS(
    SELECT 1 FROM t_relation WHERE id = $1)
AS exists;
