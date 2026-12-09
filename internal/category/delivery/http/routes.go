package http

import "github.com/go-chi/chi/v5"

func RegisterRoutes(
	router chi.Router,
	handler *Handler,
) {
	router.Route("/categories", func(r chi.Router) {
		r.Post("/", handler.CreateCategory)

		r.Get("/", handler.ListCategories)

		r.Get("/{id}", handler.GetCategoryByID)

	})
}
