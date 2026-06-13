package httpapi

import (
	"net/http"
	"time"

	"edubase-ai/internal/repository"
	"edubase-ai/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type RouterDeps struct {
	CORSOrigins []string
	Tokens      usecase.TokenService
	Users       repository.UserRepository
	Auth        *AuthHandler
	Chats       *ChatHandler
	Configs     *ConfigHandler
	Metrics     *MetricsHandler
	AdminUsers  *AdminUsersHandler
	Files       *FileUploadHandler
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Minute))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   deps.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", deps.Auth.Login)

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(deps.Tokens, deps.Users))

			r.Get("/me", deps.Auth.Me)
			r.Get("/chats", deps.Chats.List)
			r.Post("/chats", deps.Chats.Create)
			r.Get("/chats/{id}/messages", deps.Chats.Messages)
			r.Delete("/chats/{id}", deps.Chats.Delete)
			r.Patch("/chats/{id}", deps.Chats.UpdateTitle)
			r.Post("/chats/{id}/stream", deps.Chats.Stream)

			// File upload endpoints
			r.Post("/files/upload", deps.Files.UploadFile)

			r.Route("/admin", func(r chi.Router) {
				r.Use(AdminOnly)
				r.Get("/configs", deps.Configs.List)
				r.Put("/configs", deps.Configs.Upsert)
				r.Get("/metrics", deps.Metrics.Get)
				r.Get("/users", deps.AdminUsers.List)
				r.Post("/users", deps.AdminUsers.Create)
			})
		})
	})

	return r
}
