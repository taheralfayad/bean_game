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
	PhaseTrade          Phase = 4
	PhaseDrawEnd        Phase = 5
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
