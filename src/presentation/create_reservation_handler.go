package presentation

import (
	"app/src/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

type CreateReservationHandler struct {
	useCase usecase.CreateReservationUseCase
}

func NewCreateReservationHandler(uc usecase.CreateReservationUseCase) *CreateReservationHandler {
	return &CreateReservationHandler{useCase: uc}
}

type createReservationRequest struct {
	RoomID          int    `json:"room_id"`
	StartAt         string `json:"start_at"`
	EndAt           string `json:"end_at"`
	NumParticipants int    `json:"num_participants"`
}

func (h *CreateReservationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// user_id をクエリパラメータから取得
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

	// リクエストボディをパース
	var req createReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "リクエストボディの形式が正しくありません")
		return
	}

	// 時間をパース (RFC3339)
	startAt, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "start_at の形式が正しくありません（RFC3339形式で指定してください）")
		return
	}
	endAt, err := time.Parse(time.RFC3339, req.EndAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "end_at の形式が正しくありません（RFC3339形式で指定してください）")
		return
	}

	input := usecase.CreateReservationInput{
		RoomID:          req.RoomID,
		UserID:          userID,
		StartAt:         startAt,
		EndAt:           endAt,
		NumParticipants: req.NumParticipants,
	}

	output, err := h.useCase.Execute(r.Context(), input)
	if err != nil {
		status := mapCreateError(err)
		writeError(w, status, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, output)
}

func mapCreateError(err error) int {
	switch {
	case errors.Is(err, usecase.ErrOverlappingReservation):
		return http.StatusConflict
	case errors.Is(err, usecase.ErrExceedsCapacity):
		return http.StatusBadRequest
	case errors.Is(err, usecase.ErrInvalidTimeIncrement):
		return http.StatusBadRequest
	case errors.Is(err, usecase.ErrPastReservation):
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}
