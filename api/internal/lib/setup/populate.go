package setup

import (
	"context"
	"fmt"
	"os"
	"time"
	"tr-api/internal/app"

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

	seedDirRel := "/internal/lib/setup/seed"
	seedDirAbs := root + seedDirRel
	files, err := os.ReadDir(seedDirAbs)
	if err != nil {
		return err
	}

	// NOTE: sql seed scripts must be executed in specific order
	for _, file := range files {
		script := file.Name()
		err := execQuery(ctx, pool, seedDirAbs+"/"+script)
		if err != nil {
			return err
		}
	}

	reset := []string{
		"SELECT setval('t_employee_id_seq', (SELECT MAX(id) FROM t_employee));",
		"SELECT setval('t_project_id_seq', (SELECT MAX(id) FROM t_project));",
		"SELECT setval('t_role_id_seq', (SELECT MAX(id) FROM t_role));",
		"SELECT setval('t_relation_id_seq', (SELECT MAX(id) FROM t_relation));",
		"SELECT setval('t_team_id_seq', (SELECT MAX(id) FROM t_team));",
		"SELECT setval('t_tag_id_seq', (SELECT MAX(id) FROM t_tag));",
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
