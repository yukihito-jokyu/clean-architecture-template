package presentation

import (
	"app/src/usecase"
	"net/http"
	"strconv"
	"time"
)

type ListReservationsHandler struct {
	useCase usecase.ListReservationsUseCase
}

func NewListReservationsHandler(uc usecase.ListReservationsUseCase) *ListReservationsHandler {
	return &ListReservationsHandler{useCase: uc}
}

func (h *ListReservationsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	input := usecase.ListReservationsInput{}

	// user_id クエリパラメータ（オプション）
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "無効なuser_idです")
			return
		}
		input.UserID = &userID
	}

	// date クエリパラメータ（オプション）
	if dateStr := r.URL.Query().Get("date"); dateStr != "" {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "date の形式が正しくありません（YYYY-MM-DD形式で指定してください）")
			return
		}
		input.Date = &date
	}

	output, err := h.useCase.Execute(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, output)
}
