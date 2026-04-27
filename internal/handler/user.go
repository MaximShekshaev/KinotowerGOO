package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Get user from context (set by auth middleware)
	ctxUserID := r.Context().Value("user_id").(int)

	// Users can only view their own profile
	if userID != ctxUserID {
		h.respondWithError(w, http.StatusForbidden, "Access denied")
		return
	}

	user, err := h.userService.GetByID(r.Context(), userID)
	if err != nil {
		h.respondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	h.respondWithJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get user from context
	ctxUserID := r.Context().Value("user_id").(int)

	err := h.userService.Update(r.Context(), ctxUserID, &req)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "User updated successfully"})
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	ctxUserID := r.Context().Value("user_id").(int)

	err := h.userService.Delete(r.Context(), ctxUserID)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "User deleted successfully"})
}

func (h *UserHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *UserHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
