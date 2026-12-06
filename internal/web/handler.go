package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"tic-tac/internal/api"
	"tic-tac/internal/app"
	"tic-tac/internal/domain"
)

type GameService interface {
	MakeMove(gameUUID, playerUUID string, board domain.Board) (domain.Game, error)
	CreateGame(playerUUID string, vsComputer bool) (domain.Game, error)
	GetAvailableGames() ([]domain.Game, error)
	JoinGame(gameUUID, playerUUID string) error
	GetGame(gameUUID string) (domain.Game, error)
}
type Handler struct {
	service GameService
}

func NewHandler(service GameService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateGame(w http.ResponseWriter, r *http.Request) {
	playerUUID, _ := r.Context().Value(userUUIDKey).(string)
	if playerUUID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var request struct {
		VsComputer *bool `json:"vs_computer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.VsComputer == nil {
		writeError(w, http.StatusBadRequest, "vs_computer must be true or false")
		return
	}

	game, err := h.service.CreateGame(playerUUID, *request.VsComputer)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create game")
		return
	}

	writeJSON(w, http.StatusCreated, ToApiGame(game))
}
func (h *Handler) ListAvailableGames(w http.ResponseWriter, r *http.Request) {
	games, err := h.service.GetAvailableGames()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load available games")
		return
	}

	response := make([]api.GameModel, 0, len(games))
	for _, game := range games {
		response = append(response, ToApiGame(game))
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) JoinGame(w http.ResponseWriter, r *http.Request) {
	playerUUID, _ := r.Context().Value(userUUIDKey).(string)
	if playerUUID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	gameUUID := r.PathValue("uuid")
	err := h.service.JoinGame(gameUUID, playerUUID)
	switch {
	case errors.Is(err, app.ErrGameNotJoinable):
		writeError(w, http.StatusConflict, "game is not available to join")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not join game")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) GetGame(w http.ResponseWriter, r *http.Request) {
	game, err := h.service.GetGame(r.PathValue("uuid"))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "game not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load game")
	default:
		writeJSON(w, http.StatusOK, ToApiGame(game))
	}
}

func (h *Handler) PostGame(w http.ResponseWriter, r *http.Request) {
	playerUUID, _ := r.Context().Value(userUUIDKey).(string)
	if playerUUID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var request api.GameModel
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	board := ToDomainGame(request).Board
	game, err := h.service.MakeMove(r.PathValue("uuid"), playerUUID, board)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "game not found")
	case errors.Is(err, app.ErrNotGameParticipant):
		writeError(w, http.StatusForbidden, "you are not a participant in this game")
	case errors.Is(err, app.ErrNotPlayerTurn), errors.Is(err, app.ErrGameNotInProgress):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, app.ErrGameChanged):
		writeError(w, http.StatusConflict, "game changed, reload it and try again")
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSON(w, http.StatusOK, ToApiGame(game))
	}
}

func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	response := api.ErrorResponse{
		Error: message,
	}

	writeJSON(w, statusCode, response)
}
