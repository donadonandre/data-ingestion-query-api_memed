package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"api/internal/service"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) GetUserSegmentations(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("user_id")

	userID, err := strconv.Atoi(userIDStr)
	if err != nil || userID <= 0 {
		sendJSONError(w, http.StatusBadRequest, "ID de usuário inválido. Deve ser um número inteiro positivo.")
		return
	}

	response, err := h.svc.GetUserSegmentations(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			sendJSONError(w, http.StatusNotFound, err.Error())
			return
		}

		log.Printf("[ERROR] Falha ao buscar segmentações para usuário %d: %v", userID, err)
		sendJSONError(w, http.StatusInternalServerError, "Erro interno ao processar a requisição")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Falha ao encodar resposta JSON: %v", err)
	}
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func sendJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
