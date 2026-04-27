package core_router

import (
	"net/http"

	"github.com/MaximShekshaev/kinotowerGOO/internal/handler"
	internalMiddleware "github.com/MaximShekshaev/kinotowerGOO/internal/middleware"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

type Router struct {
	db             *repository.DB
	authService    service.AuthService
	authHandler    *handler.AuthHandler
	userHandler    *handler.UserHandler
	filmHandler    *handler.FilmHandler
	genderHandler  *handler.GenderHandler
	reviewHandler  *handler.ReviewHandler
	ratingHandler  *handler.RatingHandler
	authMiddleware *internalMiddleware.AuthMiddleware
}

func NewRouter(db *repository.DB) *Router {
	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	filmRepo := repository.NewFilmRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	ratingRepo := repository.NewRatingRepository(db)

	// Initialize services
	authSvc := service.NewAuthService(userRepo, "your-secret-key") // TODO: move to config
	userSvc := service.NewUserService(userRepo)
	filmSvc := service.NewFilmService(filmRepo)
	reviewSvc := service.NewReviewService(reviewRepo, filmRepo)
	ratingSvc := service.NewRatingService(ratingRepo, filmRepo)

	// Initialize handlers
	authHdl := handler.NewAuthHandler(authSvc)
	userHdl := handler.NewUserHandler(userSvc)
	filmHdl := handler.NewFilmHandler(filmSvc)
	genderHdl := handler.NewGenderHandler(service.NewGenderService(repository.NewGenderRepository(db)))
	reviewHdl := handler.NewReviewHandler(reviewSvc)
	ratingHdl := handler.NewRatingHandler(ratingSvc)

	// Initialize middleware
	authMdl := internalMiddleware.NewAuthMiddleware(authSvc)

	return &Router{
		db:             db,
		authService:    authSvc,
		authHandler:    authHdl,
		userHandler:    userHdl,
		filmHandler:    filmHdl,
		genderHandler:  genderHdl,
		reviewHandler:  reviewHdl,
		ratingHandler:  ratingHdl,
		authMiddleware: authMdl,
	}
}

func (r *Router) RegisterRoutes() http.Handler {
	router := chi.NewRouter()
	router.Use(chiMiddleware.RequestID)
	router.Use(chiMiddleware.Logger)
	router.Use(chiMiddleware.Recoverer)

	router.Route("/api/v1", func(rl chi.Router) {
		rl.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("API v1"))
		})

		// Public routes
		rl.Route("/auth", func(authRl chi.Router) {
			authRl.Post("/signup", r.authHandler.SignUp)
			authRl.Post("/signin", r.authHandler.SignIn)
		})

		rl.Mount("/films", r.filmRoutes())
		rl.Mount("/categories", r.categoryRoutes())
		rl.Mount("/countries", r.countryRoutes())
		rl.Mount("/genders", r.genderRoutes())

		// Protected routes
		rl.Route("/", func(protectedRl chi.Router) {
			protectedRl.Use(r.authMiddleware.Authenticate)

			protectedRl.Route("/users", func(userRl chi.Router) {
				userRl.Route("/{userID}", func(userIDRl chi.Router) {
					userIDRl.Get("/", r.userHandler.GetByID)
					userIDRl.Post("/reviews", r.reviewHandler.Create)
					userIDRl.Get("/reviews", r.reviewHandler.GetByUserID)
					userIDRl.Post("/ratings", r.ratingHandler.Create)
					userIDRl.Get("/ratings", r.ratingHandler.GetByUserID)

					userIDRl.Route("/reviews/{reviewID}", func(reviewRl chi.Router) {
						reviewRl.Delete("/", r.reviewHandler.Delete)
					})

					userIDRl.Route("/ratings/{ratingID}", func(ratingRl chi.Router) {
						ratingRl.Put("/", r.ratingHandler.Update)
						ratingRl.Delete("/", r.ratingHandler.Delete)
					})
				})

				userRl.Put("/", r.userHandler.Update)
				userRl.Delete("/", r.userHandler.Delete)
			})
		})
	})

	return router
}

func (r *Router) filmRoutes() http.Handler {
	router := chi.NewRouter()
	router.Get("/", r.filmHandler.GetAll)
	router.Get("/{id}", r.filmHandler.GetByID)
	router.Get("/{id}/reviews", r.reviewHandler.GetByFilmID)
	return router
}

func (r *Router) categoryRoutes() http.Handler {
	router := chi.NewRouter()
	router.Get("/", r.filmHandler.GetCategories)
	return router
}

func (r *Router) countryRoutes() http.Handler {
	router := chi.NewRouter()
	router.Get("/", r.filmHandler.GetCountries)
	return router
}

func (r *Router) genderRoutes() http.Handler {
	router := chi.NewRouter()
	router.Get("/", r.genderHandler.GetAll)
	return router
}
