-- name: RelationSelect :one
SELECT * FROM
    relation
WHERE
    id = $1;


-- name: RelationSelectByName :one
SELECT * FROM
    relation
WHERE
    name = $1;


-- name: RelationSelectMany :many
SELECT * FROM
    relation
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: RelationCount :one
SELECT COUNT(*) FROM relation;


-- name: RelationInsert :one
INSERT INTO
    relation (name)
VALUES
    ($1)
RETURNING *;


-- name: RelationUpdate :one
UPDATE
    relation
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: RelationDelete :execrows
DELETE FROM
    relation
WHERE
    id = $1;


-- name: RelationExists :one
SELECT EXISTS(
    SELECT 1 FROM relation WHERE id = $1)
AS exists;
