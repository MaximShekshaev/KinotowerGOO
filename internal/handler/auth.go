package handler

import (
	"encoding/json"
	"net/http"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req dto.SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Basic validation
	if req.FIO == "" || req.Email == "" || req.Password == "" || req.GenderID == 0 {
		h.respondWithError(w, http.StatusBadRequest, "Missing required fields")
		return
	}

	response, err := h.authService.SignUp(r.Context(), &req)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusCreated, response)
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	var req dto.SignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		h.respondWithError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	response, err := h.authService.SignIn(r.Context(), &req)
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	h.respondWithJSON(w, http.StatusOK, response)
}

func (h *AuthHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *AuthHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
