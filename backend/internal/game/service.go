package game

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/taheralfayad/bean_game/backend/internal/bean"
	"github.com/taheralfayad/bean_game/backend/internal/deck"
	"github.com/taheralfayad/bean_game/backend/internal/gameevents"
	"github.com/taheralfayad/bean_game/backend/internal/gamevariant"
)

var ErrNotEnoughCards = errors.New("not enough cards to deal starting hands")

type gameStore interface {
	CreateGame(ctx context.Context) (*Game, *Player, error)
	JoinGame(ctx context.Context, gameId uint64) (*Player, error)
	CountPlayers(ctx context.Context, gameId uint64) (uint16, error)
	ListPlayers(ctx context.Context, gameId uint64) ([]Player, error)
	StartGame(ctx context.Context, gameId uint64, variantId uint16, playerCards map[uint64][]uint16, remainingDeck []uint16) (*Game, error)
	BeginGameStart(ctx context.Context, gameId uint64) error
	AbortGameStart(ctx context.Context, gameId uint64) error
	GetNumberOfPlayerCards(ctx context.Context, gameId, playerId uint64) (uint16, error)
	GetPlayerFirstCard(ctx context.Context, gameId, playerId uint64) (*Card, error)
	DrawCards(ctx context.Context, gameId, playerId uint64, count uint16, location Location) error
	PlaceCardInField(ctx context.Context, cardId, fieldId uint64) error
	GameState(ctx context.Context, gameId uint64) (State, error)
	SetGamePhase(ctx context.Context, gameId uint64, phase Phase) error
	GetGamePhase(ctx context.Context, gameId uint64) (Phase, error)
	IsPlayerTurn(ctx context.Context, gameId, playerId uint64) (bool, error)
	PlantTradeCard(ctx context.Context, gameId, playerId, cardId, fieldId uint64) error
	CreateTrade(ctx context.Context, gameId, proposerId, recipientId uint64, giveCardIds []uint64, receiveCards []TradeCardPlant) (*Trade, error)
	DenyTrade(ctx context.Context, gameId, tradeId, playerId uint64) (*Trade, error)
	AcceptTrade(ctx context.Context, gameId, tradeId, playerId uint64, plantCards []TradeCardPlant) (*Trade, error)
	CompleteThirdPhase(ctx context.Context, gameId, playerId uint64, drawCount uint16) (uint16, error)
	GetFieldHarvestInfo(ctx context.Context, gameId, fieldId, playerId uint64) (*FieldHarvestInfo, error)
	HarvestField(ctx context.Context, gameId, fieldId, playerId uint64, redeemedCount, coins uint16) (uint32, error)
	GetPublicState(ctx context.Context, gameId uint64) (*PublicGameState, error)
	GetGameState(ctx context.Context, gameId, playerId uint64) (*GameStateResponse, error)
	GetHand(ctx context.Context, gameId, playerId uint64) (*HandResponse, error)
}

type variantFinder interface {
	FindByPlayerCount(ctx context.Context, playerCount uint16) (*gamevariant.GameVariant, error)
	FindStartingHandBySeat(ctx context.Context, variantId, seat uint16) (uint16, error)
}

type deckFinder interface {
	FindByID(ctx context.Context, id uint16) (*deck.Deck, error)
}

type beanPayoutFinder interface {
	PayoutFor(ctx context.Context, beanId, cardCount uint16) (bean.Payout, error)
}

type eventPublisher interface {
	Publish(event gameevents.Event)
}

type tokenIssuer interface {
	Issue(gameId, playerId uint64) (string, error)
}

type Service struct {
	store     gameStore
	variants  variantFinder
	decks     deckFinder
	beans     beanPayoutFinder
	publisher eventPublisher
	tokens    tokenIssuer
}

func NewService(store gameStore, variants variantFinder, decks deckFinder, beans beanPayoutFinder, publisher eventPublisher, tokens tokenIssuer) *Service {
	return &Service{store: store, variants: variants, decks: decks, beans: beans, publisher: publisher, tokens: tokens}
}

func (s *Service) CreateGame(ctx context.Context) (*Game, *Player, string, error) {
	game, player, err := s.store.CreateGame(ctx)
	if err != nil {
		return nil, nil, "", err
	}

	token, err := s.tokens.Issue(game.Id, player.Id)
	if err != nil {
		return nil, nil, "", err
	}

	return game, player, token, nil
}

func (s *Service) GetLobby(ctx context.Context, gameId uint64) (*Lobby, error) {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return nil, err
	}

	players, err := s.store.ListPlayers(ctx, gameId)
	if err != nil {
		return nil, err
	}

	lobbyPlayers := make([]LobbyPlayer, 0, len(players))
	for _, player := range players {
		lobbyPlayers = append(lobbyPlayers, LobbyPlayer{
			Id:   player.Id,
			Seat: player.Seat,
		})
	}

	return &Lobby{
		GameId:  gameId,
		State:   state,
		Players: lobbyPlayers,
	}, nil
}

func (s *Service) GetGameState(ctx context.Context, gameId, playerId uint64) (*GameStateResponse, error) {
	return s.store.GetGameState(ctx, gameId, playerId)
}

func (s *Service) GetHand(ctx context.Context, gameId, playerId uint64) (*HandResponse, error) {
	return s.store.GetHand(ctx, gameId, playerId)
}

func (s *Service) publishState(ctx context.Context, gameId uint64, handChangedFor ...uint64) {
	state, err := s.store.GetPublicState(ctx, gameId)
	if err != nil || state == nil {
		return
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.state",
		Payload: GameStateEvent{
			Revision:       state.Revision,
			Game:           state.Game,
			Players:        state.Players,
			DeckCount:      state.DeckCount,
			HandChangedFor: handChangedFor,
		},
	})
}

func (s *Service) JoinGame(ctx context.Context, gameId uint64) (*Player, string, error) {
	player, err := s.store.JoinGame(ctx, gameId)
	if err != nil {
		return nil, "", err
	}

	token, err := s.tokens.Issue(gameId, player.Id)
	if err != nil {
		return nil, "", err
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.player_joined",
		Payload: LobbyPlayer{
			Id:   player.Id,
			Seat: player.Seat,
		},
	})

	return player, token, nil
}

func (s *Service) StartGame(ctx context.Context, gameId uint64) (game *Game, err error) {
	if err := s.store.BeginGameStart(ctx, gameId); err != nil {
		return nil, err
	}

	defer func() {
		if err == nil {
			return
		}
		abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		if abortErr := s.store.AbortGameStart(abortCtx, gameId); abortErr != nil {
			err = errors.Join(err, fmt.Errorf("abort game start: %w", abortErr))
		}
	}()

	playerCount, err := s.store.CountPlayers(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if playerCount == 0 {
		return nil, ErrGameNotFound
	}

	variant, err := s.variants.FindByPlayerCount(ctx, playerCount)
	if err != nil {
		return nil, err
	}

	gameDeck, err := s.decks.FindByID(ctx, variant.DeckId)

	if err != nil {
		return nil, err
	}

	gameCards := []uint16{}

	for _, cardType := range gameDeck.Beans {
		for range cardType.CardCount {
			gameCards = append(gameCards, cardType.BeanId)
		}
	}

	shuffledCards := shuffleCards(gameCards)

	players, err := s.store.ListPlayers(ctx, gameId)

	if err != nil {
		return nil, err
	}

	playersCards := make(map[uint64][]uint16)

	for _, player := range players {
		numCards, err := s.variants.FindStartingHandBySeat(ctx, variant.Id, player.Seat)

		if err != nil {
			return &Game{}, err
		}

		if numCards > uint16(len(shuffledCards)) {
			return nil, fmt.Errorf("%w: seat %d needs %d, deck has %d left", ErrNotEnoughCards, player.Seat, numCards, len(shuffledCards))
		}

		playersCards[player.Id] = shuffledCards[:numCards:numCards]

		shuffledCards = shuffledCards[numCards:]
	}

	game, err = s.store.StartGame(ctx, gameId, variant.Id, playersCards, shuffledCards)
	if err != nil {
		return nil, err
	}

	s.publisher.Publish(gameevents.Event{
		Topic:   fmt.Sprintf("game:%d", gameId),
		Type:    "game.started",
		Payload: game,
	})

	handChangedFor := make([]uint64, 0, len(players))
	for _, player := range players {
		handChangedFor = append(handChangedFor, player.Id)
	}
	s.publishState(ctx, gameId, handChangedFor...)

	return game, nil
}

func shuffleCards(cards []uint16) []uint16 {
	shuffled := make([]uint16, len(cards))
	copy(shuffled, cards)

	for i := len(shuffled) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	return shuffled
}

func (s *Service) FirstPhase(ctx context.Context, gameId uint64, playerId uint64, fieldId uint64) (Phase, error) {
	card, err := s.store.GetPlayerFirstCard(ctx, gameId, playerId)
	if errors.Is(err, ErrCardNotFound) {
		if err := s.store.SetGamePhase(ctx, gameId, PhaseDrawTradePlant); err != nil {
			return 0, err
		}
		s.publishState(ctx, gameId)
		return PhaseDrawTradePlant, nil
	}
	if err != nil {
		return 0, err
	}

	if err := s.store.PlaceCardInField(ctx, card.Id, fieldId); err != nil {
		return 0, err
	}

	numPlayerCards, err := s.store.GetNumberOfPlayerCards(ctx, gameId, playerId)
	if err != nil {
		return 0, err
	}

	currPhase, err := s.store.GetGamePhase(ctx, gameId)
	nextPhase := PhaseDrawTradePlant

	if err != nil {
		return 0, err
	}

	if numPlayerCards > 0 && currPhase != PhasePlantOptional {
		nextPhase = PhasePlantOptional
	}

	if err := s.store.SetGamePhase(ctx, gameId, nextPhase); err != nil {
		return 0, err
	}

	s.publishState(ctx, gameId)

	return nextPhase, nil
}

func (s *Service) SecondPhase(ctx context.Context, gameId, playerId uint64) error {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return err
	}
	if state != StateStarted {
		return ErrGameNotStarted
	}

	phase, err := s.store.GetGamePhase(ctx, gameId)
	if err != nil {
		return err
	}
	if phase != PhasePlantOptional {
		return ErrWrongPhase
	}

	isTurn, err := s.store.IsPlayerTurn(ctx, gameId, playerId)
	if err != nil {
		return err
	}
	if !isTurn {
		return ErrNotPlayerTurn
	}

	if err := s.store.DrawCards(ctx, gameId, playerId, 2, LocationPlantTrade); err != nil {
		return err
	}

	if err := s.store.SetGamePhase(ctx, gameId, PhaseDrawTradePlant); err != nil {
		return err
	}

	s.publishState(ctx, gameId)

	return nil
}

type TradeCardPlant struct {
	CardId       uint64
	PlantFieldId uint64
}

type ProposeTradeInput struct {
	RecipientPlayerId uint64
	GiveCardIds       []uint64
	ReceiveCards      []TradeCardPlant
}

func (s *Service) ProposeTrade(ctx context.Context, gameId, proposerId uint64, input ProposeTradeInput) (*Trade, error) {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if state != StateStarted {
		return nil, ErrGameNotStarted
	}

	phase, err := s.store.GetGamePhase(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if phase != PhaseDrawTradePlant {
		return nil, ErrWrongPhase
	}

	isTurn, err := s.store.IsPlayerTurn(ctx, gameId, proposerId)
	if err != nil {
		return nil, err
	}
	if !isTurn {
		return nil, ErrNotPlayerTurn
	}

	if input.RecipientPlayerId == proposerId {
		return nil, ErrSelfTrade
	}

	seen := make(map[uint64]struct{}, len(input.GiveCardIds)+len(input.ReceiveCards))
	for _, cardId := range input.GiveCardIds {
		if _, ok := seen[cardId]; ok {
			return nil, ErrInvalidTrade
		}
		seen[cardId] = struct{}{}
	}
	for _, card := range input.ReceiveCards {
		if _, ok := seen[card.CardId]; ok {
			return nil, ErrInvalidTrade
		}
		seen[card.CardId] = struct{}{}
	}

	trade, err := s.store.CreateTrade(ctx, gameId, proposerId, input.RecipientPlayerId, input.GiveCardIds, input.ReceiveCards)
	if err != nil {
		return nil, err
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.trade_proposed",
		Payload: TradeProposedEvent{
			TradeId:           trade.Id,
			ProposerPlayerId:  trade.ProposerPlayerId,
			RecipientPlayerId: trade.RecipientPlayerId,
		},
	})

	return trade, nil
}

func (s *Service) DenyTrade(ctx context.Context, gameId, tradeId, playerId uint64) (*Trade, error) {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if state != StateStarted {
		return nil, ErrGameNotStarted
	}

	phase, err := s.store.GetGamePhase(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if phase != PhaseDrawTradePlant {
		return nil, ErrWrongPhase
	}

	trade, err := s.store.DenyTrade(ctx, gameId, tradeId, playerId)
	if err != nil {
		return nil, err
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.trade_denied",
		Payload: TradeDeniedEvent{
			TradeId:           trade.Id,
			ProposerPlayerId:  trade.ProposerPlayerId,
			RecipientPlayerId: trade.RecipientPlayerId,
		},
	})

	return trade, nil
}

func (s *Service) AcceptTrade(ctx context.Context, gameId, tradeId, playerId uint64, plantCards []TradeCardPlant) (*Trade, error) {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if state != StateStarted {
		return nil, ErrGameNotStarted
	}

	phase, err := s.store.GetGamePhase(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if phase != PhaseDrawTradePlant {
		return nil, ErrWrongPhase
	}

	seen := make(map[uint64]struct{}, len(plantCards))
	for _, card := range plantCards {
		if _, ok := seen[card.CardId]; ok {
			return nil, ErrInvalidTrade
		}
		seen[card.CardId] = struct{}{}
	}

	trade, err := s.store.AcceptTrade(ctx, gameId, tradeId, playerId, plantCards)
	if err != nil {
		return nil, err
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.trade_accepted",
		Payload: TradeAcceptedEvent{
			TradeId:           trade.Id,
			ProposerPlayerId:  trade.ProposerPlayerId,
			RecipientPlayerId: trade.RecipientPlayerId,
		},
	})

	s.publishState(ctx, gameId)

	return trade, nil
}

func (s *Service) CompleteThirdPhase(ctx context.Context, gameId, playerId uint64) (uint16, error) {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return 0, err
	}
	if state != StateStarted {
		return 0, ErrGameNotStarted
	}

	phase, err := s.store.GetGamePhase(ctx, gameId)
	if err != nil {
		return 0, err
	}
	if phase != PhaseDrawTradePlant {
		return 0, ErrWrongPhase
	}

	isTurn, err := s.store.IsPlayerTurn(ctx, gameId, playerId)
	if err != nil {
		return 0, err
	}
	if !isTurn {
		return 0, ErrNotPlayerTurn
	}

	playerCount, err := s.store.CountPlayers(ctx, gameId)
	if err != nil {
		return 0, err
	}

	variant, err := s.variants.FindByPlayerCount(ctx, playerCount)
	if err != nil {
		return 0, err
	}

	nextSeat, err := s.store.CompleteThirdPhase(ctx, gameId, playerId, variant.EndOfTurnDrawCount)
	if err != nil {
		return 0, err
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.turn_ended",
		Payload: TurnEndedEvent{
			CurrentSeat:  nextSeat,
			CurrentPhase: PhasePlantFirst,
		},
	})

	s.publishState(ctx, gameId, playerId)

	return nextSeat, nil
}

func (s *Service) HarvestField(ctx context.Context, gameId, fieldId, playerId uint64) (*HarvestFieldResult, error) {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return nil, err
	}
	if state != StateStarted {
		return nil, ErrGameNotStarted
	}

	isTurn, err := s.store.IsPlayerTurn(ctx, gameId, playerId)
	if err != nil {
		return nil, err
	}
	if !isTurn {
		return nil, ErrNotPlayerTurn
	}

	info, err := s.store.GetFieldHarvestInfo(ctx, gameId, fieldId, playerId)
	if err != nil {
		return nil, err
	}

	payout, err := s.beans.PayoutFor(ctx, info.BeanId, info.CardCount)
	if err != nil {
		return nil, err
	}

	totalCoins, err := s.store.HarvestField(ctx, gameId, fieldId, playerId, payout.NumCards, payout.Coins)
	if err != nil {
		return nil, err
	}

	result := &HarvestFieldResult{
		FieldId:        info.FieldId,
		BeanId:         info.BeanId,
		CardCount:      info.CardCount,
		RedeemedCount:  payout.NumCards,
		DiscardedCount: info.CardCount - payout.NumCards,
		CoinsAwarded:   payout.Coins,
		TotalCoins:     totalCoins,
	}

	s.publisher.Publish(gameevents.Event{
		Topic: fmt.Sprintf("game:%d", gameId),
		Type:  "game.field_harvested",
		Payload: FieldHarvestedEvent{
			FieldId:        result.FieldId,
			PlayerId:       playerId,
			BeanId:         result.BeanId,
			CardCount:      result.CardCount,
			RedeemedCount:  result.RedeemedCount,
			DiscardedCount: result.DiscardedCount,
			CoinsAwarded:   result.CoinsAwarded,
			TotalCoins:     result.TotalCoins,
		},
	})

	s.publishState(ctx, gameId)

	return result, nil
}

func (s *Service) ThirdPhasePlant(ctx context.Context, gameId, playerId, cardId, fieldId uint64) error {
	state, err := s.store.GameState(ctx, gameId)
	if err != nil {
		return err
	}
	if state != StateStarted {
		return ErrGameNotStarted
	}

	phase, err := s.store.GetGamePhase(ctx, gameId)
	if err != nil {
		return err
	}
	if phase != PhaseDrawTradePlant {
		return ErrWrongPhase
	}

	isTurn, err := s.store.IsPlayerTurn(ctx, gameId, playerId)
	if err != nil {
		return err
	}
	if !isTurn {
		return ErrNotPlayerTurn
	}

	if err := s.store.PlantTradeCard(ctx, gameId, playerId, cardId, fieldId); err != nil {
		return err
	}

	s.publishState(ctx, gameId)

	return nil
}
