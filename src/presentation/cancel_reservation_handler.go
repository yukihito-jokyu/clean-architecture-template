package presentation

import (
	"app/src/usecase"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type CancelReservationHandler struct {
	useCase usecase.CancelReservationUseCase
}

func NewCancelReservationHandler(uc usecase.CancelReservationUseCase) *CancelReservationHandler {
	return &CancelReservationHandler{useCase: uc}
}

func (h *CancelReservationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// パスパラメータから予約IDを取得
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "無効なIDです")
		return
	}

	// クエリパラメータから user_id を取得
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		writeError(w, http.StatusBadRequest, "user_id は必須です")
		return
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "無効なuser_idです")
		return
	}

	input := usecase.CancelReservationInput{
		ID:     id,
		UserID: userID,
	}

	err = h.useCase.Execute(r.Context(), input)
	if err != nil {
		status := mapCancelError(err)
		writeError(w, status, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func mapCancelError(err error) int {
	switch {
	case errors.Is(err, usecase.ErrCancellationTooLate):
		return http.StatusBadRequest
	case errors.Is(err, usecase.ErrUnauthorized):
		return http.StatusForbidden
	default:
		return http.StatusNotFound
	}
}
