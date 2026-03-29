package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/felip/desf5-api/internal/domain/entity"
)

type envelope map[string]any

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, envelope{"error": message})
}

func handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, entity.ErrNotFound) {
		respondError(w, http.StatusNotFound, "recurso não encontrado")
		return
	}
	var ve *entity.ValidationError
	if errors.As(err, &ve) {
		respondError(w, http.StatusBadRequest, ve.Error())
		return
	}
	respondError(w, http.StatusInternalServerError, "erro interno do servidor")
}
