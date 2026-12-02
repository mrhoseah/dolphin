package router

import (
	"net/http"
	"sort"

	"github.com/mrhoseah/dolphin/internal/app"
	"github.com/mrhoseah/dolphin/internal/router"
	"github.com/mrhoseah/dolphin/internal/template"

	"github.com/go-chi/chi/v5"
)

// Router represents the HTTP router wrapper
type Router struct {
	*router.Router
}

// New creates a new router instance
func New(app *app.App) *Router {
	return &Router{
		Router: router.New(app),
	}
}

// GetRouter returns the underlying chi router for custom route setup
func (r *Router) GetRouter() chi.Router {
	return r.Router.GetChiRouter()
}

// GetFinEngine returns the Fin template engine
func (r *Router) GetFinEngine() template.FinTemplateEngine {
	return r.Router.GetFinEngine()
}

// SetupRoutes configures Dolphin's default routes
// Call this after adding your custom routes to allow them to override defaults
func (r *Router) SetupRoutes() {
	r.Router.SetupRoutes()
}

// ServeHTTP implements http.Handler
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.Router.ServeHTTP(w, req)
}

// Route is a registered method + path pair.
type Route struct {
	Method string
	Path   string
}

// Routes returns every registered route, sorted by path then method.
func (r *Router) Routes() ([]Route, error) {
	var routes []Route
	err := chi.Walk(r.GetRouter(), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		routes = append(routes, Route{Method: method, Path: route})
		return nil
	})
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})
	return routes, err
}
