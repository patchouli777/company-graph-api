package setup

import (
	"context"
	"fmt"
	"os"
	"tr-api/internal/app"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func RecreateSchema(pool *pgxpool.Pool) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	root := app.GetProjectRoot()

	if err := goose.DownTo(db, root+"/internal/external/postgres/migrations", 0); err != nil {
		return err
	}

	return goose.UpTo(db, root+"/internal/external/postgres/migrations", 99999)
}

func Populate(ctx context.Context, pool *pgxpool.Pool) error {
	root := app.GetProjectRoot()

	scripts := []string{
		"/internal/lib/setup/seed/employee.sql",
		"/internal/lib/setup/seed/project.sql",
		"/internal/lib/setup/seed/relation.sql",
		"/internal/lib/setup/seed/role.sql",
		"/internal/lib/setup/seed/employee-project.sql",
		"/internal/lib/setup/seed/employee-relation.sql",
	}

	for _, script := range scripts {
		err := execQuery(ctx, pool, root+script)
		if err != nil {
			return err
		}
	}

	reset := []string{
		"SELECT setval('employee_id_seq', (SELECT MAX(id) FROM employee));",
		"SELECT setval('project_id_seq', (SELECT MAX(id) FROM project));",
		"SELECT setval('role_id_seq', (SELECT MAX(id) FROM role));",
		"SELECT setval('relation_id_seq', (SELECT MAX(id) FROM relation));",
	}

	for _, r := range reset {
		rows, err := pool.Query(ctx, r)
		if err != nil {
			return fmt.Errorf("error executing reset sequence query in: %v", err)
		}
		defer rows.Close()
	}

	return nil
}

func withTime(f func()) time.Duration {
	now := time.Now()
	f()
	return time.Since(now)
}

func execQuery(ctx context.Context, pool *pgxpool.Pool, queryFile string) error {
	bytes, err := os.ReadFile(queryFile)
	if err != nil {
		return fmt.Errorf("error reading %s: %v", queryFile, err)
	}

	rows, err := pool.Query(ctx, string(bytes))
	if err != nil {
		return fmt.Errorf("error executing query in %s: %v", queryFile, err)
	}
	defer rows.Close()

	return nil
}
