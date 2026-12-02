package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mrhoseah/dolphin/app/http/controllers"
	"github.com/mrhoseah/dolphin/internal/auth"
	dolphinMiddleware "github.com/mrhoseah/dolphin/internal/middleware"
)

// APIResponse is a helper type for API responses
// Use the response helpers from response.go for consistent API responses
type APIResponse = Response

// apiRoutesEnabled reports whether any built-in /api/v1 routes are on.
func (r *Router) apiRoutesEnabled() bool {
	routes := r.app.Config().Routes
	return routes.Auth || routes.Demo
}

// setupAPIRoutes registers the built-in API routes enabled in config:
// routes.auth (ROUTES_AUTH) and routes.demo (ROUTES_DEMO). Both default
// to off, so apps expose only the endpoints they define themselves.
func (r *Router) setupAPIRoutes(router chi.Router) {
	routes := r.app.Config().Routes

	authManager := auth.NewAuthManager()
	authMiddleware := dolphinMiddleware.NewAuthMiddleware(authManager, r.app.Logger())

	if routes.Auth {
		r.setupAuthAPIRoutes(router, authManager, authMiddleware)
	}
	if routes.Demo {
		r.setupDemoAPIRoutes(router, authMiddleware)
	}
}

// setupAuthAPIRoutes registers /auth/* (login, open registration, logout,
// current user and status checks).
func (r *Router) setupAuthAPIRoutes(router chi.Router, authManager *auth.AuthManager, authMiddleware *dolphinMiddleware.AuthMiddleware) {
	authController := controllers.NewAuthController(authManager, r.app.Logger())

	router.Route("/auth", func(authRoutes chi.Router) {
		// Public routes (guests only)
		authRoutes.Group(func(guest chi.Router) {
			guest.Use(authMiddleware.Guest)
			guest.Post("/login", authController.Login)
			guest.Post("/register", authController.Register)
		})

		// Protected routes (authenticated users only)
		authRoutes.Group(func(protected chi.Router) {
			protected.Use(authMiddleware.Authenticate)
			protected.Post("/logout", authController.Logout)
			protected.Get("/me", authController.Me)
		})

		// Public status routes
		authRoutes.Get("/check", authController.Check)
		authRoutes.Get("/guest", authController.Guest)
	})
}

// setupDemoAPIRoutes registers placeholder routes demonstrating auth,
// role and permission middleware. Handlers return "not implemented".
func (r *Router) setupDemoAPIRoutes(router chi.Router, authMiddleware *dolphinMiddleware.AuthMiddleware) {
	router.Group(func(api chi.Router) {
		api.Use(authMiddleware.Authenticate)
		api.Use(VersionMiddleware())
		api.Use(SanitizeMiddleware())

		api.Route("/users", func(users chi.Router) {
			users.Get("/", r.placeholderHandler)
			users.Post("/", r.placeholderHandler)
			users.Get("/{id}", r.placeholderHandler)
			users.Put("/{id}", r.placeholderHandler)
			users.Delete("/{id}", r.placeholderHandler)
		})

		// Role-based
		api.Route("/admin", func(admin chi.Router) {
			admin.Use(authMiddleware.RoleMiddleware("admin"))
			admin.Get("/dashboard", r.placeholderHandler)
			admin.Get("/users", r.placeholderHandler)
		})

		// Permission-based
		api.Route("/posts", func(posts chi.Router) {
			posts.Get("/", r.placeholderHandler)
			posts.Post("/", authMiddleware.PermissionMiddleware("write")(http.HandlerFunc(r.placeholderHandler)).ServeHTTP)
			posts.Get("/{id}", r.placeholderHandler)
			posts.Put("/{id}", authMiddleware.PermissionMiddleware("write")(http.HandlerFunc(r.placeholderHandler)).ServeHTTP)
			posts.Delete("/{id}", authMiddleware.PermissionMiddleware("delete")(http.HandlerFunc(r.placeholderHandler)).ServeHTTP)
		})
	})
}
