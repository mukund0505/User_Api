package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	appmiddleware "user-api/internal/middleware"
	"user-api/internal/product"
	"user-api/internal/user"
)

// Dependencies bundles everything routes.New needs. As you add modules
// (product, cart, order) you add their handlers here and register their
// routes the same way the user module is registered below.
type Dependencies struct {
	JWTSecret      string
	UserHandler    *user.Handler
	ProductHandler *product.Handler
}

func New(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	// Global middleware — applies to every route in every module.
	r.Use(appmiddleware.RequestID)
	r.Use(appmiddleware.Recovery)
	r.Use(appmiddleware.Logger)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(api chi.Router) {
		registerUserRoutes(api, deps)
		registerProductRoutes(api, deps) // <- future modules plug in here
		// registerCartRoutes(api, deps)
		// registerOrderRoutes(api, deps)
	})

	return r
}

func registerUserRoutes(api chi.Router, deps Dependencies) {
	h := deps.UserHandler

	api.Route("/users", func(ur chi.Router) {
		// Public routes
		ur.Post("/register", h.Register)
		ur.Post("/login", h.Login)

		// Protected routes
		ur.Group(func(pr chi.Router) {
			pr.Use(appmiddleware.Auth(deps.JWTSecret))

			pr.Get("/me", h.GetMe)
			pr.Get("/{id}", h.GetByID)
			pr.Get("/", h.List)
			pr.Patch("/{id}", h.Update)
			pr.Delete("/{id}", h.Delete)

			// Aggregation/stats endpoints
			pr.Get("/stats/by-role", h.RoleStats)
			pr.Get("/stats/signup-trend", h.SignupTrend)
		})
	})
}

func registerProductRoutes(api chi.Router, deps Dependencies) {
	h := deps.ProductHandler
	api.Route("/products", func(ur chi.Router) {
		ur.Post("/create", h.Create)

		//Protected routes
		ur.Group(func(pr chi.Router) {
			pr.Use(appmiddleware.Auth(deps.JWTSecret))

			pr.Get("/", h.GetProducts)
			pr.Get("/{id}", h.GetProductById)
		})
	})
}
