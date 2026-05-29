-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS employee (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    id_mattermost VARCHAR(255) NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS project (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS role (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS relation (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS employee_project (
    id_employee INTEGER NOT NULL,
    id_project INTEGER NOT NULL,
    role INTEGER NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (id_employee, id_project),
    UNIQUE (id_employee, role),
    FOREIGN KEY (id_employee) REFERENCES employee(id) ON DELETE CASCADE,
    FOREIGN KEY (id_project) REFERENCES project(id) ON DELETE CASCADE,
    FOREIGN KEY (role) REFERENCES role(id) ON DELETE RESTRICT
);


CREATE TABLE IF NOT EXISTS employee_relation (
    id_employee1 INTEGER NOT NULL,
    id_employee2 INTEGER NOT NULL,
    id_relation INTEGER NOT NULL,
    id_project INTEGER NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (id_employee1, id_employee2, id_relation),
    UNIQUE (id_employee1, id_employee2, id_relation),
    FOREIGN KEY (id_employee1) REFERENCES employee(id) ON DELETE CASCADE,
    FOREIGN KEY (id_employee2) REFERENCES employee(id) ON DELETE CASCADE,
    FOREIGN KEY (id_relation) REFERENCES relation(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_project) REFERENCES project(id) ON DELETE CASCADE
);


CREATE INDEX IF NOT EXISTS idx_employee_project_id_project ON employee_project(id_project);
CREATE INDEX IF NOT EXISTS idx_employee_project_role ON employee_project(role);
CREATE INDEX IF NOT EXISTS idx_employee_relation_id_employee2 ON employee_relation(id_employee2);
CREATE INDEX IF NOT EXISTS idx_employee_relation_id_relation ON employee_relation(id_relation);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_employee_project_id_project;
DROP INDEX IF EXISTS idx_employee_project_role;
DROP INDEX IF EXISTS idx_employee_relation_id_employee2;
DROP INDEX IF EXISTS idx_employee_relation_id_relation;

DROP TABLE IF EXISTS employee_relation CASCADE;
DROP TABLE IF EXISTS employee_project CASCADE;
DROP TABLE IF EXISTS employee CASCADE;
DROP TABLE IF EXISTS project CASCADE;
DROP TABLE IF EXISTS relation CASCADE;
-- +goose StatementEnd
