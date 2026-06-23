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
	"tr-api/pkg/api"

	"github.com/ggicci/httpin"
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
	employeeTagService := service.NewEmployeeTagService(q)
	teamService := service.NewTeamService(q)

	employeesHandler := controller.NewEmployeesHandler(employeeService)

	employeesListMw := httpin.NewInput(api.EmployeeListRequest{})
	employeesListHandler := employeesListMw(http.HandlerFunc(employeesHandler.List))

	employeesGetMw := httpin.NewInput(api.EmployeeGetRequest{})
	employeesGetHandler := employeesGetMw(http.HandlerFunc(employeesHandler.Get))

	apiMux.HandleFunc("GET /employees", employeesListHandler.ServeHTTP)
	apiMux.HandleFunc("GET /employees/{id}", employeesGetHandler.ServeHTTP)
	apiMux.HandleFunc("POST /employees", employeesHandler.Post)
	apiMux.HandleFunc("PATCH /employees/{id}", employeesHandler.Patch)
	apiMux.HandleFunc("DELETE /employees/{id}", employeesHandler.Delete)

	projectsHandler := controller.NewProjectsHandler(projectService)

	projectsListMw := httpin.NewInput(api.ProjectListRequest{})
	projectsListHandler := projectsListMw(http.HandlerFunc(projectsHandler.List))

	projectsGetMw := httpin.NewInput(api.ProjectGetRequest{})
	projectsGetHandler := projectsGetMw(http.HandlerFunc(projectsHandler.Get))

	apiMux.HandleFunc("GET /projects", projectsListHandler.ServeHTTP)
	apiMux.HandleFunc("GET /projects/{id}", projectsGetHandler.ServeHTTP)
	apiMux.HandleFunc("POST /projects", projectsHandler.Post)
	apiMux.HandleFunc("PATCH /projects/{id}", projectsHandler.Patch)
	apiMux.HandleFunc("DELETE /projects/{id}", projectsHandler.Delete)

	rolesHandler := controller.NewRolesHandler(roleService)
	rolesListMw := httpin.NewInput(api.RoleListRequest{})
	rolesListHandler := rolesListMw(http.HandlerFunc(rolesHandler.List))
	apiMux.HandleFunc("GET /roles", rolesListHandler.ServeHTTP)
	apiMux.HandleFunc("GET /roles/{id}", rolesHandler.Get)
	apiMux.HandleFunc("POST /roles", rolesHandler.Post)
	apiMux.HandleFunc("PATCH /roles/{id}", rolesHandler.Patch)
	apiMux.HandleFunc("DELETE /roles/{id}", rolesHandler.Delete)

	relationsHandler := controller.NewRelationsHandler(relationService)
	relationListMw := httpin.NewInput(api.RelationListRequest{})
	relationListHandler := relationListMw(http.HandlerFunc(relationsHandler.List))
	apiMux.HandleFunc("GET /relations", relationListHandler.ServeHTTP)
	apiMux.HandleFunc("GET /relations/{id}", relationsHandler.Get)
	apiMux.HandleFunc("POST /relations", relationsHandler.Post)
	apiMux.HandleFunc("PATCH /relations/{id}", relationsHandler.Patch)
	apiMux.HandleFunc("DELETE /relations/{id}", relationsHandler.Delete)

	teamHandler := controller.NewTeamHandler(teamService)
	teamListMw := httpin.NewInput(api.TeamListRequest{})
	teamListHandler := teamListMw(http.HandlerFunc(teamHandler.List))
	apiMux.HandleFunc("GET /teams", teamListHandler.ServeHTTP)
	apiMux.HandleFunc("GET /teams/{id}", teamHandler.Get)
	apiMux.HandleFunc("POST /teams", teamHandler.Post)
	apiMux.HandleFunc("PATCH /teams/{id}", teamHandler.Patch)
	apiMux.HandleFunc("DELETE /teams/{id}", teamHandler.Delete)

	tagHandler := controller.NewEmployeeTagHandler(employeeTagService)
	tagListMw := httpin.NewInput(api.EmployeeTagListRequest{})
	tagListHandler := tagListMw(http.HandlerFunc(tagHandler.List))
	apiMux.HandleFunc("GET /tags", tagListHandler.ServeHTTP)
	apiMux.HandleFunc("GET /tags/{id}", tagHandler.Get)
	apiMux.HandleFunc("POST /tags", tagHandler.Post)
	apiMux.HandleFunc("PATCH /tags/{id}", tagHandler.Patch)
	apiMux.HandleFunc("DELETE /tags/{id}", tagHandler.Delete)

	announceHandler := controller.NewAnnounceHandler()
	apiMux.HandleFunc("POST /announce", announceHandler.Post)

	mmMux := http.NewServeMux()
	surveyService := service.NewSurveyService()
	dialogHandler := mm.NewDialogHandler(a.mmClient, surveyService)
	mmMux.HandleFunc("GET /dialog", dialogHandler.Get)
	mmMux.HandleFunc("POST /dialog", dialogHandler.Post)
	mmMux.HandleFunc("POST /dialog/submit", dialogHandler.SubmitPost)

	// apiMux.HandleFunc("GET /health", healthcontroller.Get)
	apiMux.Handle("/mm/", http.StripPrefix("/mm", mmMux))
	mux.Handle("/api/", http.StripPrefix("/api", apiMux))
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
}
