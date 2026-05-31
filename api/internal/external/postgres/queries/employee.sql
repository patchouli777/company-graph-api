-- name: EmployeeInsert :one
INSERT INTO
    employee (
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
    employee
WHERE
    id = $1;


-- name: EmployeeSelectByEmail :one
SELECT * FROM
    employee
WHERE
    email = $1;


-- name: EmployeeSelectMany :many
SELECT * FROM
    employee
ORDER BY
    id
LIMIT
    $1
OFFSET
    $2;


-- name: EmployeeCount :one
SELECT COUNT(*) FROM employee;


-- name: EmployeeUpdate :one
UPDATE
    employee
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
    employee
SET
    name = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeUpdateEmail :one
UPDATE
    employee
SET
    email = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeUpdateMattermostID :one
UPDATE
    employee
SET
    id_mattermost = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
RETURNING *;


-- name: EmployeeDelete :execrows
DELETE FROM
    employee
WHERE
    id = $1;


-- name: EmployeeExists :one
SELECT EXISTS(
    SELECT 1 FROM employee WHERE id = $1)
AS exists;


-- name: EmployeeSearchByName :many
SELECT * FROM
    employee
WHERE
    name ILIKE $1
ORDER BY
    id
LIMIT
    $2
OFFSET
    $3;


-- name: EmployeeSelectWithProjects :many
SELECT
    e.*,
    json_agg(
        json_build_object(
            'id', p.id,
            'name', p.name
        )
    ) FILTER (WHERE p.id IS NOT NULL) AS projects
FROM
    employee e
LEFT JOIN
    employee_project ep
ON
    e.id = ep.id_employee
LEFT JOIN
    project p
ON
    ep.id_project = p.id
WHERE
    e.id = $1
GROUP BY
    e.id;
