-- name: ProjectSelect :one
SELECT
    p.id,
    p.name,
    p.started_at,
    p.ended_at,
    p.created_at,
    p.updated_at,
    json_agg(
        json_build_object(
            'id', e.id,
            'name', e.name,
            'email', e.email,
            'id_mattermost', e.id_mattermost,
            'role', r.name
        )
    ) FILTER (WHERE e.id IS NOT NULL) AS employees
FROM
    t_project p
LEFT JOIN
    t_employee_project ep
ON
    true = sqlc.arg('include_employees')::bool AND ep.id_project = p.id
LEFT JOIN
    t_employee e
ON
    true = sqlc.arg('include_employees')::bool AND e.id = ep.id_employee
LEFT JOIN
    t_role r
ON
    true = sqlc.arg('include_employees')::bool AND r.id = ep.id_role
WHERE
    p.id = $1
GROUP BY
    p.id;


-- name: ProjectSelectMany :many
SELECT
    p.id,
    p.name,
    p.started_at,
    p.ended_at,
    p.created_at,
    p.updated_at,
    json_agg(
        json_build_object(
            'id', e.id,
            'name', e.name,
            'email', e.email,
            'id_mattermost', e.id_mattermost,
            'role', r.name
        )
    ) FILTER (WHERE e.id IS NOT NULL) AS employees
FROM
    t_project p
LEFT JOIN
    t_employee_project ep
ON
    true = sqlc.arg('include_employees')::bool AND ep.id_project = p.id
LEFT JOIN
    t_employee e
ON
    true = sqlc.arg('include_employees')::bool AND e.id = ep.id_employee
LEFT JOIN
    t_role r
ON
    true = sqlc.arg('include_employees')::bool AND r.id = ep.id_role
GROUP BY
    p.id
ORDER BY
    p.id
LIMIT
    $1
OFFSET
    $2;


-- name: ProjectCount :one
SELECT COUNT(*) FROM t_project;


-- name: ProjectInsert :one
INSERT INTO
    t_project (name)
VALUES (
    $1
) RETURNING *;


-- name: ProjectUpdate :one
UPDATE
    t_project
SET
    name = COALESCE($2, name),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: ProjectDelete :execrows
DELETE FROM
    t_project
WHERE
    id = $1;


-- name: ProjectExists :one
SELECT EXISTS(
    SELECT 1 FROM t_project WHERE id = $1)
AS exists;
