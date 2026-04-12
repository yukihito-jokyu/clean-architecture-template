package presentation

import (
	"app/src/usecase"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type GetRoomHandler struct {
	useCase usecase.GetRoomUseCase
}

func NewGetRoomHandler(uc usecase.GetRoomUseCase) *GetRoomHandler {
	return &GetRoomHandler{useCase: uc}
}

func (h *GetRoomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "無効なIDです")
		return
	}

	output, err := h.useCase.Execute(r.Context(), usecase.GetRoomInput{ID: id})
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, output)
}
