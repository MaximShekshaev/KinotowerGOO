package handler

import (
	"encoding/json"
	"net/http"

	"github.com/MaximShekshaev/kinotowerGOO/internal/service"
)

type GenderHandler struct {
	genderService service.GenderService
}

func NewGenderHandler(genderService service.GenderService) *GenderHandler {
	return &GenderHandler{genderService: genderService}
}

func (h *GenderHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	genders, err := h.genderService.GetAll(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to get genders")
		return
	}

	h.respondWithJSON(w, http.StatusOK, genders)
}

func (h *GenderHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *GenderHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
