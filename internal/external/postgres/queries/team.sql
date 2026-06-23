-- name: TeamSelect :one
SELECT
    *
FROM
    t_team
WHERE
    id = $1;


-- name: TeamSelectByName :one
SELECT
    *
FROM
    t_team
WHERE
    name = $1;


-- name: TeamSelectMany :many
SELECT
    *
FROM
    t_team
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: TeamCount :one
SELECT COUNT(*) FROM t_team;


-- name: TeamInsert :one
INSERT INTO
    t_team (name)
VALUES
    ($1)
RETURNING *;


-- name: TeamUpdate :one
UPDATE
    t_team
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: TeamDelete :execrows
DELETE FROM
    t_team
WHERE
    id = $1;


-- name: TeamExists :one
SELECT EXISTS(
    SELECT 1 FROM t_team WHERE id = $1)
AS exists;
