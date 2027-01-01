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

type proposeTradeReceiveCard struct {
	CardId       uint64 `json:"card_id"`
	PlantFieldId uint64 `json:"plant_field_id"`
}

type proposeTradeRequest struct {
	RecipientPlayerId uint64                    `json:"recipient_player_id"`
	GiveCardIds       []uint64                  `json:"give_card_ids"`
	ReceiveCards      []proposeTradeReceiveCard `json:"receive_cards"`
}

type acceptTradeRequest struct {
	PlantCards []proposeTradeReceiveCard `json:"plant_cards"`
}

type phaseResponse struct {
	CurrentPhase Phase `json:"current_phase"`
}

type completeThirdPhaseResponse struct {
	CurrentSeat  uint16 `json:"current_seat"`
	CurrentPhase Phase  `json:"current_phase"`
}

func NewHandler(service *Service, auth *Authenticator) *Handler {
	return &Handler{service: service, auth: auth}
}

func (h *Handler) Register(r gin.IRouter) {
	r.POST("/games", h.create)
	r.GET("/games/:id/lobby", h.lobby)
	r.POST("/games/:id/join", h.join)
	r.POST("/games/:id/start", h.auth.Middleware(), h.start)
	r.GET("/games/:id/state", h.auth.Middleware(), h.gameState)
	r.GET("/games/:id/hand", h.auth.Middleware(), h.hand)
	r.POST("/games/:id/phases/first", h.auth.Middleware(), h.firstPhase)
	r.POST("/games/:id/phases/second", h.auth.Middleware(), h.secondPhase)
	r.POST("/games/:id/phases/third/plant", h.auth.Middleware(), h.thirdPhasePlant)
	r.POST("/games/:id/phases/third/complete", h.auth.Middleware(), h.completeThirdPhase)
	r.POST("/games/:id/fields/:fieldId/harvest", h.auth.Middleware(), h.harvestField)
	r.POST("/games/:id/phases/third/trades", h.auth.Middleware(), h.proposeTrade)
	r.POST("/games/:id/phases/third/trades/:tradeId/deny", h.auth.Middleware(), h.denyTrade)
	r.POST("/games/:id/phases/third/trades/:tradeId/accept", h.auth.Middleware(), h.acceptTrade)
}

func (h *Handler) create(c *gin.Context) {
	game, player, token, err := h.service.CreateGame(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, createResponse{Game: game, Player: player, Token: token})
}

func (h *Handler) lobby(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return
	}

	lobby, err := h.service.GetLobby(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, ErrGameNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	c.JSON(http.StatusOK, lobby)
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

func (h *Handler) gameState(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	state, err := h.service.GetGameState(c.Request.Context(), gameId, playerId)
	if err != nil {
		h.writeStateError(c, err)
		return
	}

	c.JSON(http.StatusOK, state)
}

func (h *Handler) hand(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	hand, err := h.service.GetHand(c.Request.Context(), gameId, playerId)
	if err != nil {
		h.writeStateError(c, err)
		return
	}

	c.JSON(http.StatusOK, hand)
}

func (h *Handler) writeStateError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound), errors.Is(err, ErrPlayerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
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

func (h *Handler) proposeTrade(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	var req proposeTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.RecipientPlayerId == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "recipient_player_id is required"})
		return
	}
	if len(req.GiveCardIds) == 0 && len(req.ReceiveCards) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trade must include at least one card"})
		return
	}
	for _, cardId := range req.GiveCardIds {
		if cardId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "give card id is required"})
			return
		}
	}
	receiveCards := make([]TradeCardPlant, 0, len(req.ReceiveCards))
	for _, card := range req.ReceiveCards {
		if card.CardId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "receive card_id is required"})
			return
		}
		if card.PlantFieldId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "receive plant_field_id is required"})
			return
		}
		receiveCards = append(receiveCards, TradeCardPlant{
			CardId:       card.CardId,
			PlantFieldId: card.PlantFieldId,
		})
	}

	trade, err := h.service.ProposeTrade(c.Request.Context(), gameId, playerId, ProposeTradeInput{
		RecipientPlayerId: req.RecipientPlayerId,
		GiveCardIds:       req.GiveCardIds,
		ReceiveCards:      receiveCards,
	})
	if err != nil {
		h.writeTradeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, trade)
}

func (h *Handler) denyTrade(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	tradeId, err := strconv.ParseUint(c.Param("tradeId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	trade, err := h.service.DenyTrade(c.Request.Context(), gameId, tradeId, playerId)
	if err != nil {
		h.writeTradeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": trade.Id, "status": trade.Status})
}

func (h *Handler) acceptTrade(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	tradeId, err := strconv.ParseUint(c.Param("tradeId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	var req acceptTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	plantCards := make([]TradeCardPlant, 0, len(req.PlantCards))
	for _, card := range req.PlantCards {
		if card.CardId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "plant card_id is required"})
			return
		}
		if card.PlantFieldId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "plant plant_field_id is required"})
			return
		}
		plantCards = append(plantCards, TradeCardPlant{
			CardId:       card.CardId,
			PlantFieldId: card.PlantFieldId,
		})
	}

	trade, err := h.service.AcceptTrade(c.Request.Context(), gameId, tradeId, playerId, plantCards)
	if err != nil {
		h.writeTradeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": trade.Id, "status": trade.Status})
}

func (h *Handler) writeTradeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound), errors.Is(err, ErrRecipientNotFound),
		errors.Is(err, ErrCardNotFound), errors.Is(err, ErrTradeNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameNotStarted), errors.Is(err, ErrWrongPhase),
		errors.Is(err, ErrTradePending), errors.Is(err, ErrTradeNotPending):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotPlayerTurn), errors.Is(err, ErrNotTradeRecipient):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, ErrSelfTrade), errors.Is(err, ErrInvalidTrade),
		errors.Is(err, ErrFieldNotOwned), errors.Is(err, ErrFieldBeanMismatch):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *Handler) gamePlayer(c *gin.Context) (uint64, uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game id"})
		return 0, 0, false
	}

	claims, ok := h.auth.ClaimsFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return 0, 0, false
	}
	if claims.GameId != id {
		c.JSON(http.StatusForbidden, gin.H{"error": "token does not match game"})
		return 0, 0, false
	}

	playerId, err := claims.PlayerId()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
		return 0, 0, false
	}

	return id, playerId, true
}

func (h *Handler) completeThirdPhase(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	nextSeat, err := h.service.CompleteThirdPhase(c.Request.Context(), gameId, playerId)
	if err != nil {
		h.writeCompleteThirdPhaseError(c, err)
		return
	}

	c.JSON(http.StatusOK, completeThirdPhaseResponse{
		CurrentSeat:  nextSeat,
		CurrentPhase: PhasePlantFirst,
	})
}

func (h *Handler) harvestField(c *gin.Context) {
	gameId, playerId, ok := h.gamePlayer(c)
	if !ok {
		return
	}

	fieldId, err := strconv.ParseUint(c.Param("fieldId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid field id"})
		return
	}

	result, err := h.service.HarvestField(c.Request.Context(), gameId, fieldId, playerId)
	if err != nil {
		h.writeHarvestFieldError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) writeHarvestFieldError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound), errors.Is(err, ErrPlayerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameNotStarted):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotPlayerTurn):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, ErrFieldNotOwned), errors.Is(err, ErrFieldEmpty), errors.Is(err, ErrInvalidHarvest):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *Handler) writeCompleteThirdPhaseError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrGameNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrGameNotStarted), errors.Is(err, ErrWrongPhase),
		errors.Is(err, ErrTradePending), errors.Is(err, ErrThirdPhaseIncomplete):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotPlayerTurn):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotEnoughCardsToDraw):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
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
	case errors.Is(err, ErrGameNotStarted), errors.Is(err, ErrWrongPhase):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotPlayerTurn):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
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
