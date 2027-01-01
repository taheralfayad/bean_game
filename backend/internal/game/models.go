package game

import "github.com/taheralfayad/bean_game/backend/internal/deck"

type State string

const (
	StateLobby    State = "lobby"
	StateStarting State = "starting"
	StateStarted  State = "started"
)

type Location string

const (
	LocationDraw       Location = "draw"
	LocationDiscard    Location = "discard"
	LocationHand       Location = "hand"
	LocationField      Location = "field"
	LocationRedeemed   Location = "redeemed"
	LocationPlantTrade Location = "plant_trade"
)

type Phase uint16

const (
	PhasePlantFirst     Phase = 1
	PhasePlantOptional  Phase = 2
	PhaseDrawTradePlant Phase = 3
	PhaseDrawEnd        Phase = 4
)

type Game struct {
	Id            uint64  `json:"id"`
	ShuffleNumber uint16  `json:"shuffle_number"`
	CurrentSeat   uint16  `json:"current_seat"`
	CurrentPhase  Phase   `json:"current_phase"`
	VariantId     *uint16 `json:"variant_id"`
	State         State   `json:"state"`
}

type Card struct {
	Id       uint64   `json:"id"`
	GameId   uint64   `json:"game_id"`
	BeanId   uint16   `json:"bean_id"`
	Location Location `json:"location"`
	Position *uint16  `json:"position"`
	PlayerId *uint64  `json:"player_id"`
	FieldId  *uint64  `json:"field_id"`
}

type Player struct {
	Id    uint64          `json:"id"`
	Seat  uint16          `json:"seat"`
	Cards []deck.DeckBean `json:"cards"`
}

type LobbyPlayer struct {
	Id   uint64 `json:"id"`
	Seat uint16 `json:"seat"`
}

type Lobby struct {
	GameId  uint64        `json:"game_id"`
	State   State         `json:"state"`
	Players []LobbyPlayer `json:"players"`
}

type StateCard struct {
	Id       uint64 `json:"id"`
	BeanId   uint16 `json:"bean_id"`
	BeanName string `json:"bean_name"`
}

type PublicField struct {
	Id       uint64      `json:"id"`
	BeanId   *uint16     `json:"bean_id"`
	BeanName *string     `json:"bean_name"`
	Cards    []StateCard `json:"cards"`
}

type PublicPlayer struct {
	Id         uint64        `json:"id"`
	Seat       uint16        `json:"seat"`
	Coins      uint32        `json:"coins"`
	Fields     []PublicField `json:"fields"`
	PlantTrade []StateCard   `json:"plant_trade"`
}

type PublicGameState struct {
	Revision  uint64         `json:"revision"`
	Game      Game           `json:"game"`
	Players   []PublicPlayer `json:"players"`
	DeckCount uint16         `json:"deck_count"`
}

type GameStateResponse struct {
	Revision  uint64         `json:"revision"`
	Game      Game           `json:"game"`
	Players   []PublicPlayer `json:"players"`
	DeckCount uint16         `json:"deck_count"`
	Me        MeState        `json:"me"`
}

type MeState struct {
	Id    uint64      `json:"id"`
	Seat  uint16      `json:"seat"`
	Coins uint32      `json:"coins"`
	Hand  []StateCard `json:"hand"`
}

type HandResponse struct {
	Revision uint64      `json:"revision"`
	Hand     []StateCard `json:"hand"`
}

type GameStateEvent struct {
	Revision       uint64         `json:"revision"`
	Game           Game           `json:"game"`
	Players        []PublicPlayer `json:"players"`
	DeckCount      uint16         `json:"deck_count"`
	HandChangedFor []uint64       `json:"hand_changed_for,omitempty"`
}

type Trade struct {
	Id                uint64               `json:"id"`
	GameId            uint64               `json:"game_id"`
	ProposerPlayerId  uint64               `json:"proposer_player_id"`
	RecipientPlayerId uint64               `json:"recipient_player_id"`
	Status            string               `json:"status"`
	Give              []TradeCard          `json:"give"`
	Receive           []RequestedTradeCard `json:"receive"`
}

type TradeCard struct {
	CardId uint64 `json:"card_id"`
	BeanId uint16 `json:"bean_id"`
}

type RequestedTradeCard struct {
	CardId       uint64 `json:"card_id"`
	BeanId       uint16 `json:"bean_id"`
	PlantFieldId uint64 `json:"plant_field_id"`
}

type TradeProposedEvent struct {
	TradeId           uint64 `json:"trade_id"`
	ProposerPlayerId  uint64 `json:"proposer_player_id"`
	RecipientPlayerId uint64 `json:"recipient_player_id"`
}

type TradeDeniedEvent struct {
	TradeId           uint64 `json:"trade_id"`
	ProposerPlayerId  uint64 `json:"proposer_player_id"`
	RecipientPlayerId uint64 `json:"recipient_player_id"`
}

type TradeAcceptedEvent struct {
	TradeId           uint64 `json:"trade_id"`
	ProposerPlayerId  uint64 `json:"proposer_player_id"`
	RecipientPlayerId uint64 `json:"recipient_player_id"`
}

type TurnEndedEvent struct {
	CurrentSeat  uint16 `json:"current_seat"`
	CurrentPhase Phase  `json:"current_phase"`
}

type FieldHarvestInfo struct {
	FieldId   uint64
	BeanId    uint16
	CardCount uint16
}

type HarvestFieldResult struct {
	FieldId        uint64 `json:"field_id"`
	BeanId         uint16 `json:"bean_id"`
	CardCount      uint16 `json:"card_count"`
	RedeemedCount  uint16 `json:"redeemed_count"`
	DiscardedCount uint16 `json:"discarded_count"`
	CoinsAwarded   uint16 `json:"coins_awarded"`
	TotalCoins     uint32 `json:"total_coins"`
}

type FieldHarvestedEvent struct {
	FieldId        uint64 `json:"field_id"`
	PlayerId       uint64 `json:"player_id"`
	BeanId         uint16 `json:"bean_id"`
	CardCount      uint16 `json:"card_count"`
	RedeemedCount  uint16 `json:"redeemed_count"`
	DiscardedCount uint16 `json:"discarded_count"`
	CoinsAwarded   uint16 `json:"coins_awarded"`
	TotalCoins     uint32 `json:"total_coins"`
}
