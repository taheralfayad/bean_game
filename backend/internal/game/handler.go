package game

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/taheralfayad/bean_game/backend/internal/gamevariant"
)

type Handler struct {
	service *Service
	auth    *Authenticator
}

type createResponse struct {
	Game   *Game   `json:"game"`
	Player *Player `json:"player"`
	Token  string  `json:"token"`
}

type joinResponse struct {
	Player *Player `json:"player"`
	Token  string  `json:"token"`
}

type firstPhaseRequest struct {
	FieldId uint64 `json:"field_id"`
}

type thirdPhasePlantRequest struct {
	CardId  uint64 `json:"card_id"`
	FieldId uint64 `json:"field_id"`
}

type phaseResponse struct {
	CurrentPhase Phase `json:"current_phase"`
}

func NewHandler(service *Service, auth *Authenticator) *Handler {
	return &Handler{service: service, auth: auth}
}

func (h *Handler) Register(r gin.IRouter) {
	r.POST("/games", h.create)
	r.POST("/games/:id/join", h.join)
	r.POST("/games/:id/start", h.auth.Middleware(), h.start)
	r.POST("/games/:id/phases/first", h.auth.Middleware(), h.firstPhase)
	r.POST("/games/:id/phases/second", h.auth.Middleware(), h.secondPhase)
	r.POST("/games/:id/phases/third/plant", h.auth.Middleware(), h.thirdPhasePlant)
}

func (h *Handler) create(c *gin.Context) {
	game, player, token, err := h.service.CreateGame(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, createResponse{Game: game, Player: player, Token: token})
}

func (h *Handler) join(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return
	}

	player, token, err := h.service.JoinGame(c.Request.Context(), id)
	if err != nil {
		h.writeJoinError(c, err)
		return
	}

	c.JSON(http.StatusCreated, joinResponse{Player: player, Token: token})
}

func (h *Handler) writeJoinError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameStarted):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *Handler) start(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return
	}

	claims, ok := h.auth.ClaimsFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if claims.GameId != id {
		c.JSON(http.StatusForbidden, gin.H{"error": "token does not match game"})
		return
	}

	game, err := h.service.StartGame(c.Request.Context(), id)
	if err != nil {
		h.writeStartError(c, err)
		return
	}

	c.JSON(http.StatusOK, game)
}

func (h *Handler) firstPhase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return
	}

	claims, ok := h.auth.ClaimsFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if claims.GameId != id {
		c.JSON(http.StatusForbidden, gin.H{"error": "token does not match game"})
		return
	}

	playerId, err := claims.PlayerId()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
		return
	}

	var req firstPhaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.FieldId == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field_id is required"})
		return
	}

	phase, err := h.service.FirstPhase(c.Request.Context(), id, playerId, req.FieldId)
	if err != nil {
		h.writeFirstPhaseError(c, err)
		return
	}

	c.JSON(http.StatusOK, phaseResponse{CurrentPhase: phase})
}

func (h *Handler) secondPhase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return
	}

	claims, ok := h.auth.ClaimsFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if claims.GameId != id {
		c.JSON(http.StatusForbidden, gin.H{"error": "token does not match game"})
		return
	}

	playerId, err := claims.PlayerId()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
		return
	}

	if err := h.service.SecondPhase(c.Request.Context(), id, playerId); err != nil {
		h.writeSecondPhaseError(c, err)
		return
	}

	c.JSON(http.StatusOK, phaseResponse{CurrentPhase: PhaseDrawTradePlant})
}

func (h *Handler) thirdPhasePlant(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return
	}

	claims, ok := h.auth.ClaimsFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if claims.GameId != id {
		c.JSON(http.StatusForbidden, gin.H{"error": "token does not match game"})
		return
	}

	playerId, err := claims.PlayerId()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
		return
	}

	var req thirdPhasePlantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.CardId == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "card_id is required"})
		return
	}
	if req.FieldId == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field_id is required"})
		return
	}

	if err := h.service.ThirdPhasePlant(c.Request.Context(), id, playerId, req.CardId, req.FieldId); err != nil {
		h.writeThirdPhasePlantError(c, err)
		return
	}

	c.JSON(http.StatusOK, phaseResponse{CurrentPhase: PhaseDrawTradePlant})
}

func (h *Handler) writeThirdPhasePlantError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrCardNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameNotStarted):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrWrongPhase):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotPlayerTurn):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, ErrFieldNotOwned):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, ErrFieldBeanMismatch):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *Handler) writeSecondPhaseError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotEnoughCardsToDraw):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *Handler) writeFirstPhaseError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrCardNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrFieldNotOwned):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *Handler) writeStartError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameStarted):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameStarting):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameNotStarting):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrPlayersChanged):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotEnoughCards):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, gamevariant.ErrNoMatch):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
