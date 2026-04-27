package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
	"github.com/go-chi/chi/v5"
)

type ReviewHandler struct {
	reviewService service.ReviewService
}

func NewReviewHandler(reviewService service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviewService: reviewService}
}

func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req dto.CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.FilmID <= 0 {
		h.respondWithError(w, http.StatusBadRequest, "Film ID is required")
		return
	}
	if req.Message == "" {
		h.respondWithError(w, http.StatusBadRequest, "Message is required")
		return
	}

	ctxUserID := r.Context().Value("user_id").(int)
	if userID != ctxUserID {
		h.respondWithError(w, http.StatusForbidden, "Access denied")
		return
	}

	review, err := h.reviewService.Create(r.Context(), ctxUserID, req.FilmID, &req)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to create review")
		return
	}

	h.respondWithJSON(w, http.StatusCreated, review)
}

func (h *ReviewHandler) GetByFilmID(w http.ResponseWriter, r *http.Request) {
	filmIDStr := chi.URLParam(r, "id")
	filmID, err := strconv.Atoi(filmIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid film ID")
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

	response, err := h.reviewService.GetByFilmID(r.Context(), filmID, page, size)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get reviews")
		return
	}

	h.respondWithJSON(w, http.StatusOK, response)
}

func (h *ReviewHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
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

	response, err := h.reviewService.GetByUserID(r.Context(), ctxUserID, page, size)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get reviews")
		return
	}

	h.respondWithJSON(w, http.StatusOK, response)
}

func (h *ReviewHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	if userIDStr == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing user ID")
		return
	}

	reviewIDStr := chi.URLParam(r, "reviewID")
	reviewID, err := strconv.Atoi(reviewIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid review ID")
		return
	}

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

	err = h.reviewService.Delete(r.Context(), reviewID, ctxUserID)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to delete review")
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Review deleted successfully"})
}

func (h *ReviewHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *ReviewHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
