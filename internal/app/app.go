package app

import (
	"context"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"shortlink/internal/config"
	"shortlink/internal/model"
	"shortlink/internal/service"
	"shortlink/web"
)

type LinkRepository interface {
	CreateLink(ctx context.Context, code, originalURL string) (model.Link, error)
	GetLinkByCode(ctx context.Context, code string) (model.Link, error)
	ListRecentLinks(ctx context.Context, limit int) ([]model.Link, error)
	GetStatsByCode(ctx context.Context, code string, limit int) (model.LinkStats, error)
	RecordClick(ctx context.Context, linkID int64, referer, userAgent string) error
}

type App struct {
	cfg         config.Config
	repo        LinkRepository
	logger      *log.Logger
	templates   *template.Template
	static      http.Handler
	codeFactory service.ShortCodeGenerator
}

func New(cfg config.Config, repo LinkRepository, logger *log.Logger) (*App, error) {
	templates, err := loadTemplates(strings.TrimRight(cfg.BaseURL, "/"))
	if err != nil {
		return nil, err
	}

	staticFS, err := fs.Sub(web.Files, "static")
	if err != nil {
		return nil, err
	}

	return &App{
		cfg:         cfg,
		repo:        repo,
		logger:      logger,
		templates:   templates,
		static:      http.FileServer(http.FS(staticFS)),
		codeFactory: service.NewShortCodeGenerator(),
	}, nil
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/static/") {
		http.StripPrefix("/static/", a.static).ServeHTTP(w, r)
		return
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/":
		a.handleHome(w, r)
		return
	case r.Method == http.MethodPost && r.URL.Path == "/links":
		a.handleCreateLinkHTML(w, r)
		return
	case r.Method == http.MethodPost && r.URL.Path == "/api/links":
		a.handleCreateLinkAPI(w, r)
		return
	}

	segments := splitPath(r.URL.Path)
	switch {
	case r.Method == http.MethodGet && len(segments) == 2 && segments[0] == "r":
		a.handleRedirect(w, r, segments[1])
	case r.Method == http.MethodGet && len(segments) == 3 && segments[0] == "links" && segments[2] == "stats":
		a.handleStatsHTML(w, r, segments[1])
	case r.Method == http.MethodGet && len(segments) == 3 && segments[0] == "api" && segments[1] == "links":
		a.handleGetLinkAPI(w, r, segments[2])
	case r.Method == http.MethodGet && len(segments) == 4 && segments[0] == "api" && segments[1] == "links" && segments[3] == "stats":
		a.handleGetStatsAPI(w, r, segments[2])
	default:
		a.respondNotFound(w, r)
	}
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}
