-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS t_employee (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    id_mattermost VARCHAR(255) NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS t_project (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    started_at TIMESTAMP WITH TIME ZONE DEFAULT NULL,
    ended_at TIMESTAMP WITH TIME ZONE DEFAULT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS t_role (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS t_relation (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS t_employee_project (
    id_employee INTEGER NOT NULL,
    id_project INTEGER NOT NULL,
    id_role INTEGER NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (id_employee, id_project),
    FOREIGN KEY (id_employee) REFERENCES t_employee(id) ON DELETE CASCADE,
    FOREIGN KEY (id_project) REFERENCES t_project(id) ON DELETE CASCADE,
    FOREIGN KEY (id_role) REFERENCES t_role(id) ON DELETE RESTRICT
);


CREATE TABLE IF NOT EXISTS t_employee_relation (
    id_employee1 INTEGER NOT NULL,
    id_employee2 INTEGER NOT NULL,
    id_relation INTEGER NOT NULL,
    id_project INTEGER NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (id_employee1, id_employee2, id_relation),
    UNIQUE (id_employee1, id_employee2, id_relation),
    FOREIGN KEY (id_employee1) REFERENCES t_employee(id) ON DELETE CASCADE,
    FOREIGN KEY (id_employee2) REFERENCES t_employee(id) ON DELETE CASCADE,
    FOREIGN KEY (id_relation) REFERENCES t_relation(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_project) REFERENCES t_project(id) ON DELETE CASCADE
);


CREATE INDEX IF NOT EXISTS idx_employee_project_id_project ON t_employee_project(id_project);
CREATE INDEX IF NOT EXISTS idx_employee_project_role ON t_employee_project(id_role);
CREATE INDEX IF NOT EXISTS idx_employee_relation_id_employee2 ON t_employee_relation(id_employee2);
CREATE INDEX IF NOT EXISTS idx_employee_relation_id_relation ON t_employee_relation(id_relation);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_employee_project_id_project;
DROP INDEX IF EXISTS idx_employee_project_role;
DROP INDEX IF EXISTS idx_employee_relation_id_employee2;
DROP INDEX IF EXISTS idx_employee_relation_id_relation;

DROP TABLE IF EXISTS t_employee_relation CASCADE;
DROP TABLE IF EXISTS t_employee_project CASCADE;
DROP TABLE IF EXISTS t_employee CASCADE;
DROP TABLE IF EXISTS t_project CASCADE;
DROP TABLE IF EXISTS t_relation CASCADE;

-- +goose StatementEnd
