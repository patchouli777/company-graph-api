package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"tr-api/internal/external/postgres"
	"tr-api/internal/external/postgres/queries"
	"tr-api/internal/lib/mw"
	"tr-api/internal/service"
	controller "tr-api/internal/transport/http"

	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
)

type App struct {
	log  *slog.Logger
	pool *pgxpool.Pool
}

func NewApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.Open(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %v", err)
	}

	log := NewLogger(cfg.Logger)
	slog.SetDefault(log)

	return &App{
		log:  log,
		pool: pool,
	}, nil
}

func (a *App) CreateHandler() http.Handler {
	mux := http.NewServeMux()
	a.addRoutes(mux)
	panicRecovery := mw.PanicRecovery(a.log)
	logging := mw.Logging(a.log)
	return mw.RequestID(panicRecovery(mw.JSONResponse(mw.CORS(logging(mux)))))
}

func (a *App) addRoutes(mux *http.ServeMux) {
	apiMux := http.NewServeMux()

	q := queries.New(a.pool)
	employeeService := service.NewEmployeeService(q)

	employeesHandler := controller.NewEmployeesHandler(employeeService)
	apiMux.HandleFunc("GET /employees", employeesHandler.List)
	apiMux.HandleFunc("GET /employees/{id}", employeesHandler.Get)
	apiMux.HandleFunc("POST /employees", employeesHandler.Post)
	apiMux.HandleFunc("PATCH /employees/{id}", employeesHandler.Patch)
	apiMux.HandleFunc("DELETE /employees/{id}", employeesHandler.Delete)

	relationsHandler := controller.NewRelationsHandler()
	apiMux.HandleFunc("GET /relations", relationsHandler.Get)

	projectsHandler := controller.NewProjectsHandler()
	apiMux.HandleFunc("GET /projects", projectsHandler.Get)

	rolesHandler := controller.NewRolesHandler()
	apiMux.HandleFunc("GET /roles", rolesHandler.Get)

	announceHandler := controller.NewAnnounceHandler()
	apiMux.HandleFunc("POST /announce", announceHandler.Post)

	// apiMux.HandleFunc("GET /health", healthcontroller.Get)
	mux.Handle("/api/", http.StripPrefix("/api", apiMux))
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
}
