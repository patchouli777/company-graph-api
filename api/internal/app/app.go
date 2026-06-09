package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"tr-api/internal/external/mattermost"
	"tr-api/internal/external/postgres"
	"tr-api/internal/external/postgres/queries"
	"tr-api/internal/lib/mw"
	"tr-api/internal/service"
	controller "tr-api/internal/transport/http"
	"tr-api/internal/transport/http/mm"

	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
)

type App struct {
	log      *slog.Logger
	pool     *pgxpool.Pool
	mmClient *mattermost.Client
}

func NewApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.Open(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %v", err)
	}

	log := NewLogger(cfg.Logger)
	slog.SetDefault(log)
	mattermostClient, err := mattermost.NewClient(cfg.Mattermost, log)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize mattermost client")
	}

	return &App{
		log:      log,
		pool:     pool,
		mmClient: mattermostClient,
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
	projectService := service.NewProjectService(q)
	roleService := service.NewRoleService(q)
	relationService := service.NewRelationService(q)

	employeesHandler := controller.NewEmployeesHandler(employeeService)
	apiMux.HandleFunc("GET /employees", employeesHandler.List)
	apiMux.HandleFunc("GET /employees/{id}", employeesHandler.Get)
	apiMux.HandleFunc("POST /employees", employeesHandler.Post)
	apiMux.HandleFunc("PATCH /employees/{id}", employeesHandler.Patch)
	apiMux.HandleFunc("DELETE /employees/{id}", employeesHandler.Delete)

	projectsHandler := controller.NewProjectsHandler(projectService)
	apiMux.HandleFunc("GET /projects", projectsHandler.List)
	apiMux.HandleFunc("GET /projects/{id}", projectsHandler.Get)
	apiMux.HandleFunc("POST /projects", projectsHandler.Post)
	apiMux.HandleFunc("PATCH /projects/{id}", projectsHandler.Patch)
	apiMux.HandleFunc("DELETE /projects/{id}", projectsHandler.Delete)

	rolesHandler := controller.NewRolesHandler(roleService)
	apiMux.HandleFunc("GET /roles", rolesHandler.List)
	apiMux.HandleFunc("GET /roles/{id}", rolesHandler.Get)
	apiMux.HandleFunc("POST /roles", rolesHandler.Post)
	apiMux.HandleFunc("PATCH /roles/{id}", rolesHandler.Patch)
	apiMux.HandleFunc("DELETE /roles/{id}", rolesHandler.Delete)

	relationsHandler := controller.NewRelationsHandler(relationService)
	apiMux.HandleFunc("GET /relations", relationsHandler.List)
	apiMux.HandleFunc("GET /relations/{id}", relationsHandler.Get)
	apiMux.HandleFunc("POST /relations", relationsHandler.Post)
	apiMux.HandleFunc("PATCH /relations/{id}", relationsHandler.Patch)
	apiMux.HandleFunc("DELETE /relations/{id}", relationsHandler.Delete)

	announceHandler := controller.NewAnnounceHandler()
	apiMux.HandleFunc("POST /announce", announceHandler.Post)

	mmMux := http.NewServeMux()
	dialogHandler := mm.NewDialogHandler(a.mmClient)
	mmMux.HandleFunc("GET /dialog", dialogHandler.Get)
	mmMux.HandleFunc("POST /dialog", dialogHandler.Post)
	mmMux.HandleFunc("POST /dialog/submit", dialogHandler.SubmitPost)

	// apiMux.HandleFunc("GET /health", healthcontroller.Get)
	apiMux.Handle("/mm/", http.StripPrefix("/mm", mmMux))
	mux.Handle("/api/", http.StripPrefix("/api", apiMux))
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
}
