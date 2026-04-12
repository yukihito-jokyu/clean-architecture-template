package presentation

import (
	"app/src/usecase"
	"encoding/json"
	"net/http"
)

type ListRoomsHandler struct {
	useCase usecase.ListRoomsUseCase
}

func NewListRoomsHandler(uc usecase.ListRoomsUseCase) *ListRoomsHandler {
	return &ListRoomsHandler{useCase: uc}
}

func (h *ListRoomsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	output, err := h.useCase.Execute(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, output)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
