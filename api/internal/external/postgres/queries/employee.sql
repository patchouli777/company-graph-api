-- name: EmployeeInsert :one
INSERT INTO
    t_employee (
        name,
        email,
        id_mattermost)
VALUES (
    $1,
    $2,
    $3
) RETURNING *;


-- name: EmployeeSelect :one
SELECT * FROM
    t_employee
WHERE
    id = $1;


-- name: EmployeeSelectByEmail :one
SELECT * FROM
    t_employee
WHERE
    email = $1;


-- name: EmployeeCount :one
SELECT COUNT(*) FROM t_employee;


-- name: EmployeeUpdate :one
UPDATE
    t_employee
SET
    name = COALESCE($2, name),
    email = COALESCE($3, email),
    id_mattermost = COALESCE($4, id_mattermost),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeUpdateFullName :one
UPDATE
    t_employee
SET
    name = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeUpdateEmail :one
UPDATE
    t_employee
SET
    email = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeUpdateMattermostID :one
UPDATE
    t_employee
SET
    id_mattermost = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeDelete :execrows
DELETE FROM
    t_employee
WHERE
    id = $1;


-- name: EmployeeExists :one
SELECT EXISTS(
    SELECT 1 FROM t_employee WHERE id = $1)
AS exists;


-- name: EmployeeSearchByName :many
SELECT * FROM
    t_employee
WHERE
    name ILIKE $1
ORDER BY
    id
LIMIT
    $2
OFFSET
    $3;


-- name: EmployeeSelectWithProjects :one
SELECT
    e.*,
    json_agg(
        json_build_object(
            'id', p.id,
            'name', p.name
        )
    ) FILTER (WHERE p.id IS NOT NULL) AS projects
FROM
    t_employee e
LEFT JOIN
    t_employee_project ep
ON
    e.id = ep.id_employee
LEFT JOIN
    t_project p
ON
    ep.id_project = p.id
WHERE
    e.id = $1
GROUP BY
    e.id;


-- TODO: add role & filtering for projects
-- name: EmployeeSelectFull :one
SELECT
    e.*,
    COALESCE(
        json_agg(
            json_build_object(
                'id', p.id,
                'name', p.name,
                'started_at', p.started_at,
                'ended_at', p.ended_at
            )
        )
        , '[]'
    )::jsonb
    AS projects
FROM
    t_employee e
LEFT JOIN
    t_employee_project ep
ON
    e.id = ep.id_employee
LEFT JOIN
    t_project p
ON
    ep.id_project = p.id
WHERE
    e.id = $1
GROUP BY
    e.id;


-- name: EmployeeSelectManyWithProjects :many
SELECT
    e.*,
    json_agg(
        json_build_object(
            'id', p.id,
            'name', p.name
        )
    ) FILTER (WHERE p.id IS NOT NULL) AS projects
FROM
    t_employee e
LEFT JOIN
    t_employee_project ep
    ON e.id = ep.id_employee
LEFT JOIN
    t_project p
ON
    ep.id_project = p.id
GROUP BY
    e.id
ORDER BY
    e.id
LIMIT
    $1
OFFSET
    $2;
