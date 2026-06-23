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


-- name: EmployeeSelectByEmail :one
SELECT * FROM
    t_employee
WHERE
    email = $1;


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


-- name: EmployeeSelect :one
SELECT
    e.*,
    COALESCE(
        (SELECT
            json_agg(
                json_build_object('id', p.id, 'name', p.name)
            )
        FROM
            t_employee_project ep2
        JOIN
            t_project p
        ON
            ep2.id_project = p.id
        JOIN
            t_role r
        ON
            ep2.id_role = r.id
        WHERE
            sqlc.arg('include_projects')::bool
        AND
            ep2.id_employee = e.id
        ), '[]'
    )::jsonb AS projects
FROM
    t_employee e
WHERE
    e.id = $1;


-- name: EmployeeSelectMany :many
SELECT
    e.*,
    COALESCE(
        (SELECT
            json_agg(
                json_build_object('id', p.id, 'name', p.name)
            )
        FROM
            t_employee_project ep2
        JOIN
            t_project p
        ON
            ep2.id_project = p.id
        JOIN
            t_role r
        ON
            ep2.id_role = r.id
        WHERE
            sqlc.arg('include_projects')::bool
        AND
            ep2.id_employee = e.id
        ), '[]'
    )::jsonb AS projects
FROM
    t_employee e
GROUP BY
    e.id
ORDER BY
    e.id
LIMIT
    $1
OFFSET
    $2;
