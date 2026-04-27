package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
	"github.com/go-chi/chi/v5"
)

type RatingHandler struct {
	ratingService service.RatingService
}

func NewRatingHandler(ratingService service.RatingService) *RatingHandler {
	return &RatingHandler{ratingService: ratingService}
}

func (h *RatingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req dto.CreateRatingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.FilmID <= 0 {
		h.respondWithError(w, http.StatusBadRequest, "Film ID is required")
		return
	}
	if req.Ball < 0 || req.Ball > 10 {
		h.respondWithError(w, http.StatusBadRequest, "Rating must be between 0 and 10")
		return
	}

	ctxUserID := r.Context().Value("user_id").(int)
	if userID != ctxUserID {
		h.respondWithError(w, http.StatusForbidden, "Access denied")
		return
	}

	rating, err := h.ratingService.Create(r.Context(), ctxUserID, req.FilmID, &req)
	if err != nil {
		if err.Error() == "rating already exists for this film" {
			h.respondWithError(w, http.StatusConflict, err.Error())
		} else {
			h.respondWithError(w, http.StatusInternalServerError, "Failed to create rating")
		}
		return
	}

	h.respondWithJSON(w, http.StatusCreated, rating)
}

func (h *RatingHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	ctxUserID := r.Context().Value("user_id").(int)
	if userID != ctxUserID {
		h.respondWithError(w, http.StatusForbidden, "Access denied")
		return
	}

	page := 1
	size := 10
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if sizeStr := r.URL.Query().Get("size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			size = s
		}
	}

	response, err := h.ratingService.GetByUserID(r.Context(), ctxUserID, page, size)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get ratings")
		return
	}

	h.respondWithJSON(w, http.StatusOK, response)
}

func (h *RatingHandler) Update(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	ratingIDStr := chi.URLParam(r, "ratingID")
	ratingID, err := strconv.Atoi(ratingIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid rating ID")
		return
	}

	var req dto.CreateRatingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Ball < 0 || req.Ball > 10 {
		h.respondWithError(w, http.StatusBadRequest, "Rating must be between 0 and 10")
		return
	}

	ctxUserID := r.Context().Value("user_id").(int)
	if userID != ctxUserID {
		h.respondWithError(w, http.StatusForbidden, "Access denied")
		return
	}

	err = h.ratingService.Update(r.Context(), ctxUserID, ratingID, &req)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to update rating")
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Rating updated successfully"})
}

func (h *RatingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	ratingIDStr := chi.URLParam(r, "ratingID")
	ratingID, err := strconv.Atoi(ratingIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid rating ID")
		return
	}

	ctxUserID := r.Context().Value("user_id").(int)
	if userID != ctxUserID {
		h.respondWithError(w, http.StatusForbidden, "Access denied")
		return
	}

	err = h.ratingService.Delete(r.Context(), ctxUserID, ratingID)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to delete rating")
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Rating deleted successfully"})
}

func (h *RatingHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *RatingHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
