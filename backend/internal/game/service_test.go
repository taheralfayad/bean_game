package game

import (
	"context"
	"errors"
	"testing"

	"github.com/taheralfayad/bean_game/backend/internal/bean"
	"github.com/taheralfayad/bean_game/backend/internal/deck"
	"github.com/taheralfayad/bean_game/backend/internal/gameevents"
	"github.com/taheralfayad/bean_game/backend/internal/gamevariant"
)

type fakeStore struct {
	createdGame    *Game
	createdPlayer  *Player
	createErr      error
	createCalled   bool
	joinedPlayer   *Player
	joinErr        error
	joinCalled     bool
	joinGameId     uint64
	playerCount    uint16
	countErr       error
	countCalled    bool
	counts         []uint16
	players        []Player
	listErr        error
	listCalled     bool
	listGameId     uint64
	startCalled    bool
	startCalls     int
	startedGameId  uint64
	startedVariant uint16
	startedCards   map[uint64][]uint16
	startedDeck    []uint16
	startErrs      []error
	startErr       error
	beginCalled    bool
	beginErr       error
	abortCalled    bool
	abortErr       error
	playerCards    uint16
	playerCardsErr error
	firstCard      *Card
	firstCardErr   error
	drawCalled     bool
	drawGameId     uint64
	drawPlayerId   uint64
	drawCount      uint16
	drawLocation   Location
	drawErr        error
	placeCalled    bool
	placeCardId    uint64
	placeFieldId   uint64
	placeErr       error
	phaseSet       bool
	phaseGameId    uint64
	phase          Phase
	phaseErr       error
	state          State
	stateErr       error
	isTurn         bool
	isTurnErr      error
	isTurnCalled   bool
	isTurnGameId   uint64
	isTurnPlayerId uint64
	plantCalled    bool
	plantGameId    uint64
	plantPlayerId  uint64
	plantCardId    uint64
	plantFieldId   uint64
	plantErr       error
	publicState    *PublicGameState
	publicStateErr error
	gameState      *GameStateResponse
	gameStateErr   error
	hand           *HandResponse
	handErr        error
}

func (f *fakeStore) CreateGame(ctx context.Context) (*Game, *Player, error) {
	f.createCalled = true
	if f.createErr != nil {
		return nil, nil, f.createErr
	}
	return f.createdGame, f.createdPlayer, nil
}

func (f *fakeStore) JoinGame(ctx context.Context, gameId uint64) (*Player, error) {
	f.joinCalled = true
	f.joinGameId = gameId
	if f.joinErr != nil {
		return nil, f.joinErr
	}
	return f.joinedPlayer, nil
}

func (f *fakeStore) CountPlayers(ctx context.Context, gameId uint64) (uint16, error) {
	f.countCalled = true
	if len(f.counts) > 0 {
		count := f.counts[0]
		f.counts = f.counts[1:]
		return count, f.countErr
	}
	return f.playerCount, f.countErr
}

func (f *fakeStore) ListPlayers(ctx context.Context, gameId uint64) ([]Player, error) {
	f.listCalled = true
	f.listGameId = gameId
	return f.players, f.listErr
}

func (f *fakeStore) StartGame(ctx context.Context, gameId uint64, variantId uint16, playerCards map[uint64][]uint16, remainingDeck []uint16) (*Game, error) {
	f.startCalled = true
	f.startCalls++
	f.startedGameId = gameId
	f.startedVariant = variantId
	f.startedCards = playerCards
	f.startedDeck = remainingDeck
	if len(f.startErrs) > 0 {
		err := f.startErrs[0]
		f.startErrs = f.startErrs[1:]
		if err != nil {
			return nil, err
		}
	}
	if f.startErr != nil {
		return nil, f.startErr
	}
	return &Game{Id: gameId, VariantId: &variantId}, nil
}

func (f *fakeStore) BeginGameStart(ctx context.Context, gameId uint64) error {
	f.beginCalled = true
	return f.beginErr
}

func (f *fakeStore) AbortGameStart(ctx context.Context, gameId uint64) error {
	f.abortCalled = true
	return f.abortErr
}

func (f *fakeStore) GetNumberOfPlayerCards(ctx context.Context, gameId, playerId uint64) (uint16, error) {
	return f.playerCards, f.playerCardsErr
}

func (f *fakeStore) GetPlayerFirstCard(ctx context.Context, gameId, playerId uint64) (*Card, error) {
	if f.firstCardErr != nil {
		return nil, f.firstCardErr
	}
	return f.firstCard, nil
}

func (f *fakeStore) DrawCards(ctx context.Context, gameId, playerId uint64, count uint16, location Location) error {
	f.drawCalled = true
	f.drawGameId = gameId
	f.drawPlayerId = playerId
	f.drawCount = count
	f.drawLocation = location
	return f.drawErr
}

func (f *fakeStore) PlaceCardInField(ctx context.Context, cardId, fieldId uint64) error {
	f.placeCardId = cardId
	f.placeFieldId = fieldId
	f.placeCalled = true
	return f.placeErr
}

func (f *fakeStore) SetGamePhase(ctx context.Context, gameId uint64, phase Phase) error {
	f.phaseGameId = gameId
	f.phase = phase
	f.phaseSet = true
	return f.phaseErr
}

func (f *fakeStore) GetGamePhase(ctx context.Context, gameId uint64) (Phase, error) {
	return f.phase, f.phaseErr
}

func (f *fakeStore) GameState(ctx context.Context, gameId uint64) (State, error) {
	return f.state, f.stateErr
}

func (f *fakeStore) IsPlayerTurn(ctx context.Context, gameId, playerId uint64) (bool, error) {
	f.isTurnCalled = true
	f.isTurnGameId = gameId
	f.isTurnPlayerId = playerId
	return f.isTurn, f.isTurnErr
}

func (f *fakeStore) PlantTradeCard(ctx context.Context, gameId, playerId, cardId, fieldId uint64) error {
	f.plantCalled = true
	f.plantGameId = gameId
	f.plantPlayerId = playerId
	f.plantCardId = cardId
	f.plantFieldId = fieldId
	return f.plantErr
}

func (f *fakeStore) GetPublicState(ctx context.Context, gameId uint64) (*PublicGameState, error) {
	return f.publicState, f.publicStateErr
}

func (f *fakeStore) GetGameState(ctx context.Context, gameId, playerId uint64) (*GameStateResponse, error) {
	return f.gameState, f.gameStateErr
}

func (f *fakeStore) GetHand(ctx context.Context, gameId, playerId uint64) (*HandResponse, error) {
	return f.hand, f.handErr
}

func (f *fakeStore) CreateTrade(ctx context.Context, gameId, proposerId, recipientId uint64, giveCardIds []uint64, receiveCards []TradeCardPlant) (*Trade, error) {
	return nil, nil
}

func (f *fakeStore) DenyTrade(ctx context.Context, gameId, tradeId, playerId uint64) (*Trade, error) {
	return nil, nil
}

func (f *fakeStore) AcceptTrade(ctx context.Context, gameId, tradeId, playerId uint64, plantCards []TradeCardPlant) (*Trade, error) {
	return nil, nil
}

func (f *fakeStore) CompleteThirdPhase(ctx context.Context, gameId, playerId uint64, drawCount uint16) (uint16, error) {
	return 0, nil
}

func (f *fakeStore) GetFieldHarvestInfo(ctx context.Context, gameId, fieldId, playerId uint64) (*FieldHarvestInfo, error) {
	return nil, nil
}

func (f *fakeStore) HarvestField(ctx context.Context, gameId, fieldId, playerId uint64, redeemedCount, coins uint16) (uint32, error) {
	return 0, nil
}

type fakeBeanPayouts struct {
	payout bean.Payout
	err    error
}

func (f *fakeBeanPayouts) PayoutFor(ctx context.Context, beanId, cardCount uint16) (bean.Payout, error) {
	return f.payout, f.err
}

type fakeVariants struct {
	variant     *gamevariant.GameVariant
	err         error
	playerCount uint16
	called      bool
	cardCount   uint16
	handErr     error
	handSeat    uint16
}

func (f *fakeVariants) FindByPlayerCount(ctx context.Context, playerCount uint16) (*gamevariant.GameVariant, error) {
	f.called = true
	f.playerCount = playerCount
	return f.variant, f.err
}

func (f *fakeVariants) FindStartingHandBySeat(ctx context.Context, variantId, seat uint16) (uint16, error) {
	f.handSeat = seat
	return f.cardCount, f.handErr
}

type fakeDeckFinder struct {
	id     uint16
	deck   *deck.Deck
	err    error
	called bool
}

func (f *fakeDeckFinder) FindByID(ctx context.Context, id uint16) (*deck.Deck, error) {
	f.called = true
	f.id = id
	return f.deck, f.err
}

type fakePublisher struct {
	events []gameevents.Event
}

func (f *fakePublisher) Publish(event gameevents.Event) {
	f.events = append(f.events, event)
}

type fakeTokenIssuer struct {
	token    string
	err      error
	gameId   uint64
	playerId uint64
	called   bool
}

func (f *fakeTokenIssuer) Issue(gameId, playerId uint64) (string, error) {
	f.called = true
	f.gameId = gameId
	f.playerId = playerId
	return f.token, f.err
}

func TestCreateGame(t *testing.T) {
	wantGame := &Game{Id: 7}
	wantPlayer := &Player{Id: 8}
	store := &fakeStore{createdGame: wantGame, createdPlayer: wantPlayer}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	game, player, token, err := service.CreateGame(context.Background())
	if err != nil {
		t.Fatalf("CreateGame() error = %v", err)
	}
	if !store.createCalled {
		t.Fatal("CreateGame was not called")
	}
	if game != wantGame {
		t.Errorf("game = %v, want %v", game, wantGame)
	}
	if player != wantPlayer {
		t.Errorf("player = %v, want %v", player, wantPlayer)
	}
	if token != "" {
		t.Errorf("token = %q, want empty", token)
	}
}

func TestCreateGameError(t *testing.T) {
	want := errors.New("db down")
	store := &fakeStore{createErr: want}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	_, _, _, err := service.CreateGame(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestJoinGame(t *testing.T) {
	wantPlayer := &Player{Id: 8, Seat: 2}
	store := &fakeStore{joinedPlayer: wantPlayer}
	publisher := &fakePublisher{}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	player, token, err := service.JoinGame(context.Background(), 12)
	if err != nil {
		t.Fatalf("JoinGame() error = %v", err)
	}
	if !store.joinCalled {
		t.Fatal("JoinGame was not called")
	}
	if store.joinGameId != 12 {
		t.Errorf("joined game id = %d, want 12", store.joinGameId)
	}
	if player != wantPlayer {
		t.Errorf("player = %v, want %v", player, wantPlayer)
	}
	if token != "" {
		t.Errorf("token = %q, want empty", token)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(publisher.events))
	}
	if publisher.events[0].Topic != "game:12" {
		t.Errorf("event topic = %q, want %q", publisher.events[0].Topic, "game:12")
	}
	if publisher.events[0].Type != "game.player_joined" {
		t.Errorf("event type = %q, want %q", publisher.events[0].Type, "game.player_joined")
	}
	wantPayload := LobbyPlayer{Id: 8, Seat: 2}
	if publisher.events[0].Payload != wantPayload {
		t.Errorf("event payload = %v, want %v", publisher.events[0].Payload, wantPayload)
	}
}

func TestGetLobby(t *testing.T) {
	store := &fakeStore{
		state: StateLobby,
		players: []Player{
			{Id: 8, Seat: 1},
			{Id: 9, Seat: 2},
		},
	}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	lobby, err := service.GetLobby(context.Background(), 12)
	if err != nil {
		t.Fatalf("GetLobby error = %v", err)
	}
	if lobby.GameId != 12 {
		t.Fatalf("game id = %d, want 12", lobby.GameId)
	}
	if lobby.State != StateLobby {
		t.Fatalf("state = %q, want %q", lobby.State, StateLobby)
	}
	if len(lobby.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(lobby.Players))
	}
	if lobby.Players[0] != (LobbyPlayer{Id: 8, Seat: 1}) || lobby.Players[1] != (LobbyPlayer{Id: 9, Seat: 2}) {
		t.Fatalf("players = %+v", lobby.Players)
	}
}

func TestGetGameState(t *testing.T) {
	want := &GameStateResponse{
		Revision: 4,
		Game:     Game{Id: 12, State: StateStarted},
		Me: MeState{
			Id:   8,
			Seat: 1,
			Hand: []StateCard{{Id: 44, BeanId: 3, BeanName: "Blue Bean"}},
		},
	}
	store := &fakeStore{gameState: want}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	got, err := service.GetGameState(context.Background(), 12, 8)
	if err != nil {
		t.Fatalf("GetGameState error = %v", err)
	}
	if got != want {
		t.Fatalf("GetGameState = %+v, want %+v", got, want)
	}
}

func TestGetHand(t *testing.T) {
	want := &HandResponse{
		Revision: 5,
		Hand:     []StateCard{{Id: 44, BeanId: 3, BeanName: "Blue Bean"}},
	}
	store := &fakeStore{hand: want}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	got, err := service.GetHand(context.Background(), 12, 8)
	if err != nil {
		t.Fatalf("GetHand error = %v", err)
	}
	if got != want {
		t.Fatalf("GetHand = %+v, want %+v", got, want)
	}
}

func TestSecondPhasePublishesState(t *testing.T) {
	store := &fakeStore{
		state:  StateStarted,
		phase:  PhasePlantOptional,
		isTurn: true,
		publicState: &PublicGameState{
			Revision:  3,
			Game:      Game{Id: 12, State: StateStarted, CurrentPhase: PhaseDrawTradePlant},
			DeckCount: 14,
		},
	}
	publisher := &fakePublisher{}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	if err := service.SecondPhase(context.Background(), 12, 8); err != nil {
		t.Fatalf("SecondPhase() error = %v", err)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(publisher.events))
	}
	event := publisher.events[0]
	if event.Type != "game.state" {
		t.Errorf("event type = %q, want game.state", event.Type)
	}
	payload, ok := event.Payload.(GameStateEvent)
	if !ok {
		t.Fatalf("payload = %T, want GameStateEvent", event.Payload)
	}
	if payload.Revision != 3 {
		t.Errorf("revision = %d, want 3", payload.Revision)
	}
	if payload.DeckCount != 14 {
		t.Errorf("deck count = %d, want 14", payload.DeckCount)
	}
}

func TestGetLobbyNotFound(t *testing.T) {
	store := &fakeStore{stateErr: ErrGameNotFound}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	_, err := service.GetLobby(context.Background(), 12)
	if !errors.Is(err, ErrGameNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrGameNotFound)
	}
	if store.listCalled {
		t.Fatal("ListPlayers was called for a missing game")
	}
}

func TestJoinGameNotFound(t *testing.T) {
	store := &fakeStore{joinErr: ErrGameNotFound}
	publisher := &fakePublisher{}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	_, _, err := service.JoinGame(context.Background(), 12)
	if !errors.Is(err, ErrGameNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrGameNotFound)
	}
	if len(publisher.events) != 0 {
		t.Fatalf("published events = %d, want 0", len(publisher.events))
	}
}

func TestJoinGameAlreadyStarted(t *testing.T) {
	store := &fakeStore{joinErr: ErrGameStarted}
	publisher := &fakePublisher{}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	_, _, err := service.JoinGame(context.Background(), 12)
	if !errors.Is(err, ErrGameStarted) {
		t.Fatalf("error = %v, want %v", err, ErrGameStarted)
	}
	if len(publisher.events) != 0 {
		t.Fatalf("published events = %d, want 0", len(publisher.events))
	}
}

func TestStartGame(t *testing.T) {
	store := &fakeStore{
		playerCount: 4,
		players:     []Player{{Id: 8, Seat: 1}, {Id: 9, Seat: 2}},
	}
	variants := &fakeVariants{variant: &gamevariant.GameVariant{Id: 9, DeckId: 3}, cardCount: 1}
	decks := &fakeDeckFinder{deck: &deck.Deck{Id: 3, Beans: []deck.DeckBean{{BeanId: 5, CardCount: 2}}}}
	publisher := &fakePublisher{}
	service := NewService(store, variants, decks, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	game, err := service.StartGame(context.Background(), 12)
	if err != nil {
		t.Fatalf("StartGame() error = %v", err)
	}

	if game.Id != 12 {
		t.Errorf("Id = %d, want 12", game.Id)
	}
	if game.VariantId == nil || *game.VariantId != 9 {
		t.Errorf("VariantId = %v, want 9", game.VariantId)
	}
	if variants.playerCount != 4 {
		t.Errorf("variant lookup count = %d, want 4", variants.playerCount)
	}
	if !store.startCalled {
		t.Fatal("StartGame was not called")
	}
	if store.startedVariant != 9 {
		t.Errorf("started variant = %d, want 9", store.startedVariant)
	}
	if len(store.startedCards) != 2 {
		t.Fatalf("started hands = %d, want 2", len(store.startedCards))
	}
	for playerId, cards := range store.startedCards {
		if len(cards) != 1 {
			t.Errorf("player %d hand = %v, want 1 card", playerId, cards)
		}
	}
	if len(store.startedDeck) != 0 {
		t.Errorf("remaining deck = %v, want empty", store.startedDeck)
	}
	if !decks.called {
		t.Fatal("FindByID was not called")
	}
	if decks.id != 3 {
		t.Errorf("deck lookup id = %d, want 3", decks.id)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(publisher.events))
	}
	if publisher.events[0].Topic != "game:12" {
		t.Errorf("event topic = %q, want %q", publisher.events[0].Topic, "game:12")
	}
	if publisher.events[0].Type != "game.started" {
		t.Errorf("event type = %q, want %q", publisher.events[0].Type, "game.started")
	}
}

func TestSecondPhase(t *testing.T) {
	store := &fakeStore{state: StateStarted, phase: PhasePlantOptional, isTurn: true}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	if err := service.SecondPhase(context.Background(), 12, 8); err != nil {
		t.Fatalf("SecondPhase() error = %v", err)
	}
	if !store.drawCalled {
		t.Fatal("DrawCards was not called")
	}
	if store.drawGameId != 12 {
		t.Errorf("draw game id = %d, want 12", store.drawGameId)
	}
	if store.drawPlayerId != 8 {
		t.Errorf("draw player id = %d, want 8", store.drawPlayerId)
	}
	if store.drawCount != 2 {
		t.Errorf("draw count = %d, want 2", store.drawCount)
	}
	if store.drawLocation != LocationPlantTrade {
		t.Errorf("draw location = %q, want %q", store.drawLocation, LocationPlantTrade)
	}
	if !store.phaseSet {
		t.Fatal("SetGamePhase was not called")
	}
	if store.phaseGameId != 12 {
		t.Errorf("phase game id = %d, want 12", store.phaseGameId)
	}
	if store.phase != PhaseDrawTradePlant {
		t.Errorf("phase = %d, want %d", store.phase, PhaseDrawTradePlant)
	}
}

func TestSecondPhaseDrawError(t *testing.T) {
	store := &fakeStore{
		state:   StateStarted,
		phase:   PhasePlantOptional,
		isTurn:  true,
		drawErr: ErrNotEnoughCardsToDraw,
	}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	err := service.SecondPhase(context.Background(), 12, 8)
	if !errors.Is(err, ErrNotEnoughCardsToDraw) {
		t.Fatalf("error = %v, want %v", err, ErrNotEnoughCardsToDraw)
	}
	if store.phaseSet {
		t.Fatal("SetGamePhase was called after a draw error")
	}
}

func TestSecondPhaseErrors(t *testing.T) {
	tests := []struct {
		name    string
		store   *fakeStore
		wantErr error
	}{
		{name: "not started", store: &fakeStore{state: StateLobby}, wantErr: ErrGameNotStarted},
		{name: "wrong phase", store: &fakeStore{state: StateStarted, phase: PhasePlantFirst}, wantErr: ErrWrongPhase},
		{name: "not player turn", store: &fakeStore{state: StateStarted, phase: PhasePlantOptional}, wantErr: ErrNotPlayerTurn},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

			err := service.SecondPhase(context.Background(), 12, 8)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.store.drawCalled {
				t.Fatal("DrawCards was called after a validation error")
			}
		})
	}
}

func TestThirdPhasePlant(t *testing.T) {
	store := &fakeStore{state: StateStarted, phase: PhaseDrawTradePlant, isTurn: true}
	service := NewService(store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	if err := service.ThirdPhasePlant(context.Background(), 12, 8, 44, 77); err != nil {
		t.Fatalf("ThirdPhasePlant() error = %v", err)
	}
	if !store.isTurnCalled {
		t.Fatal("IsPlayerTurn was not called")
	}
	if store.isTurnGameId != 12 || store.isTurnPlayerId != 8 {
		t.Errorf("turn check = game %d player %d, want 12 8", store.isTurnGameId, store.isTurnPlayerId)
	}
	if !store.plantCalled {
		t.Fatal("PlantTradeCard was not called")
	}
	if store.plantGameId != 12 || store.plantPlayerId != 8 || store.plantCardId != 44 || store.plantFieldId != 77 {
		t.Errorf("plant args = game %d player %d card %d field %d, want 12 8 44 77",
			store.plantGameId, store.plantPlayerId, store.plantCardId, store.plantFieldId)
	}
}

func TestThirdPhasePlantErrors(t *testing.T) {
	plantErr := errors.New("db down")
	tests := []struct {
		name      string
		store     *fakeStore
		wantErr   error
		wantPlant bool
	}{
		{name: "not started", store: &fakeStore{state: StateLobby}, wantErr: ErrGameNotStarted},
		{name: "wrong phase", store: &fakeStore{state: StateStarted, phase: PhasePlantFirst}, wantErr: ErrWrongPhase},
		{name: "not player turn", store: &fakeStore{state: StateStarted, phase: PhaseDrawTradePlant, isTurn: false}, wantErr: ErrNotPlayerTurn},
		{name: "plant error", store: &fakeStore{state: StateStarted, phase: PhaseDrawTradePlant, isTurn: true, plantErr: plantErr}, wantErr: plantErr, wantPlant: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.store, &fakeVariants{}, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

			err := service.ThirdPhasePlant(context.Background(), 12, 8, 44, 77)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.store.plantCalled != tt.wantPlant {
				t.Errorf("PlantTradeCard called = %v, want %v", tt.store.plantCalled, tt.wantPlant)
			}
		})
	}
}

func TestStartGameNoPlayers(t *testing.T) {
	store := &fakeStore{playerCount: 0}
	variants := &fakeVariants{variant: &gamevariant.GameVariant{Id: 9}}
	service := NewService(store, variants, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	_, err := service.StartGame(context.Background(), 12)
	if !errors.Is(err, ErrGameNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrGameNotFound)
	}
	if variants.called {
		t.Fatal("variant lookup was called for an empty game")
	}
	if store.startCalled {
		t.Fatal("StartGame was called for an empty game")
	}
}

func TestStartGameCountError(t *testing.T) {
	want := errors.New("db down")
	store := &fakeStore{countErr: want}
	variants := &fakeVariants{variant: &gamevariant.GameVariant{Id: 9}}
	service := NewService(store, variants, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	_, err := service.StartGame(context.Background(), 12)
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if store.startCalled {
		t.Fatal("StartGame was called after a count error")
	}
}

func TestStartGameVariantNotFound(t *testing.T) {
	store := &fakeStore{playerCount: 4}
	variants := &fakeVariants{err: gamevariant.ErrNoMatch}
	service := NewService(store, variants, &fakeDeckFinder{}, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	_, err := service.StartGame(context.Background(), 12)
	if !errors.Is(err, gamevariant.ErrNoMatch) {
		t.Fatalf("error = %v, want %v", err, gamevariant.ErrNoMatch)
	}
	if store.startCalled {
		t.Fatal("StartGame was called after a variant error")
	}
}

func TestStartGameNotEnoughCards(t *testing.T) {
	store := &fakeStore{
		playerCount: 4,
		players:     []Player{{Id: 8, Seat: 1}, {Id: 9, Seat: 2}},
	}
	variants := &fakeVariants{variant: &gamevariant.GameVariant{Id: 9, DeckId: 3}, cardCount: 2}
	decks := &fakeDeckFinder{deck: &deck.Deck{Id: 3, Beans: []deck.DeckBean{{BeanId: 5, CardCount: 3}}}}
	publisher := &fakePublisher{}
	service := NewService(store, variants, decks, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	_, err := service.StartGame(context.Background(), 12)
	if !errors.Is(err, ErrNotEnoughCards) {
		t.Fatalf("error = %v, want %v", err, ErrNotEnoughCards)
	}
	if store.startCalled {
		t.Fatal("StartGame was called with an undersized deck")
	}
	if len(publisher.events) != 0 {
		t.Fatalf("published events = %d, want 0", len(publisher.events))
	}
}

func TestStartGameDeckError(t *testing.T) {
	want := errors.New("db down")
	store := &fakeStore{playerCount: 4}
	variants := &fakeVariants{variant: &gamevariant.GameVariant{Id: 9, DeckId: 3}}
	decks := &fakeDeckFinder{err: want}
	publisher := &fakePublisher{}
	service := NewService(store, variants, decks, &fakeBeanPayouts{}, publisher, &fakeTokenIssuer{})

	_, err := service.StartGame(context.Background(), 12)
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if len(publisher.events) != 0 {
		t.Fatalf("published events = %d, want 0", len(publisher.events))
	}
}

func TestStartGameStoreError(t *testing.T) {
	want := ErrGameStarted
	store := &fakeStore{playerCount: 4, startErr: want}
	variants := &fakeVariants{variant: &gamevariant.GameVariant{Id: 9}}
	decks := &fakeDeckFinder{deck: &deck.Deck{Id: 3}}
	service := NewService(store, variants, decks, &fakeBeanPayouts{}, &fakePublisher{}, &fakeTokenIssuer{})

	_, err := service.StartGame(context.Background(), 12)
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}
