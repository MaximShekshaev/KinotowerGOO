package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
	"github.com/go-chi/chi/v5"
)

type FilmHandler struct {
	filmService service.FilmService
}

func NewFilmHandler(filmService service.FilmService) *FilmHandler {
	return &FilmHandler{filmService: filmService}
}

func (h *FilmHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	filters := &dto.FilmFilters{
		Page: 1,
		Size: 10,
	}

	// Parse query parameters
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			filters.Page = page
		}
	}
	if sizeStr := r.URL.Query().Get("size"); sizeStr != "" {
		if size, err := strconv.Atoi(sizeStr); err == nil && size > 0 && size <= 100 {
			filters.Size = size
		}
	}
	if categoryIDStr := r.URL.Query().Get("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.Atoi(categoryIDStr); err == nil {
			filters.CategoryID = &categoryID
		}
	}
	if countryIDStr := r.URL.Query().Get("country_id"); countryIDStr != "" {
		if countryID, err := strconv.Atoi(countryIDStr); err == nil {
			filters.CountryID = &countryID
		}
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filters.Search = &search
	}
	if sortBy := r.URL.Query().Get("sort_by"); sortBy != "" {
		filters.SortBy = &sortBy
	}
	if sortOrder := r.URL.Query().Get("sort_order"); sortOrder != "" {
		filters.SortOrder = &sortOrder
	}

	response, err := h.filmService.GetAll(r.Context(), filters)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get films")
		return
	}

	h.respondWithJSON(w, http.StatusOK, response)
}

func (h *FilmHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	filmIDStr := chi.URLParam(r, "id")
	filmID, err := strconv.Atoi(filmIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid film ID")
		return
	}

	film, err := h.filmService.GetByID(r.Context(), filmID)
	if err != nil {
		h.respondWithError(w, http.StatusNotFound, "Film not found")
		return
	}

	h.respondWithJSON(w, http.StatusOK, film)
}

func (h *FilmHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.filmService.GetCategories(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get categories")
		return
	}

	h.respondWithJSON(w, http.StatusOK, categories)
}

func (h *FilmHandler) GetCountries(w http.ResponseWriter, r *http.Request) {
	countries, err := h.filmService.GetCountries(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get countries")
		return
	}

	h.respondWithJSON(w, http.StatusOK, countries)
}

func (h *FilmHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *FilmHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
