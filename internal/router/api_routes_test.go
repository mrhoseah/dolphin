package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/mrhoseah/dolphin/internal/app"
	"github.com/mrhoseah/dolphin/internal/config"
	"github.com/mrhoseah/dolphin/internal/database"
	"go.uber.org/zap"
)

func newTestApp(t *testing.T, routes config.RoutesConfig) *app.App {
	t.Helper()
	t.Chdir(t.TempDir()) // keep maintenance/storage files out of the repo
	cfg := &config.Config{Routes: routes}
	cfg.App.Environment = "testing"
	cfg.Database = config.DatabaseConfig{Driver: "sqlite", Database: ":memory:"}
	db, err := database.New(&cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	return app.New(cfg, zap.NewNop(), db)
}

func newTestRouter(t *testing.T, routes config.RoutesConfig) *Router {
	t.Helper()
	r := New(newTestApp(t, routes))
	r.SetupRoutes()
	return r
}

func apiRoutes(t *testing.T, r *Router) []string {
	t.Helper()
	var out []string
	err := chi.Walk(r.GetChiRouter(), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/api/") {
			out = append(out, method+" "+route)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func hasRoute(routes []string, prefix string) bool {
	for _, r := range routes {
		if strings.Contains(r, prefix) {
			return true
		}
	}
	return false
}

func TestBuiltInAPIRoutesAreOffByDefault(t *testing.T) {
	r := newTestRouter(t, config.RoutesConfig{})
	if routes := apiRoutes(t, r); len(routes) != 0 {
		t.Fatalf("expected no /api routes by default, got %v", routes)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader("{}")))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("register should be 404 when routes.auth is off, got %d", rec.Code)
	}
}

func TestAuthRoutesOptIn(t *testing.T) {
	routes := apiRoutes(t, newTestRouter(t, config.RoutesConfig{Auth: true}))
	if !hasRoute(routes, "POST /api/v1/auth/login") || !hasRoute(routes, "POST /api/v1/auth/register") {
		t.Fatalf("auth routes missing: %v", routes)
	}
	if hasRoute(routes, "/api/v1/posts") || hasRoute(routes, "/api/v1/admin") {
		t.Fatalf("demo routes should stay off: %v", routes)
	}
}

func TestDemoRoutesOptIn(t *testing.T) {
	routes := apiRoutes(t, newTestRouter(t, config.RoutesConfig{Demo: true}))
	if !hasRoute(routes, "/api/v1/posts") || !hasRoute(routes, "/api/v1/admin/users") {
		t.Fatalf("demo routes missing: %v", routes)
	}
	if hasRoute(routes, "/api/v1/auth") {
		t.Fatalf("auth routes should stay off: %v", routes)
	}
}

// An app's own /api routes must work whether or not built-in routes are on.
func TestAppAPIRoutesCoexist(t *testing.T) {
	for _, on := range []bool{false, true} {
		r := New(newTestApp(t, config.RoutesConfig{Auth: on}))
		r.GetChiRouter().Get("/api/products", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
		r.SetupRoutes()
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest("GET", "/api/products", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("auth=%v: app route got %d %q", on, rec.Code, rec.Body.String())
		}
	}
}
