export type endpointMap = Record<string, string>;

export type GameState = 'lobby' | 'starting' | 'started';

export type Phase = 1 | 2 | 3 | 4;

export interface Game {
	id: number;
	shuffle_number: number;
	current_seat: number;
	current_phase: Phase;
	variant_id: number | null;
	state: GameState;
}

export interface DeckBean {
	bean_id: number;
	card_count: number;
}

export interface Player {
	id: number;
	seat: number;
	cards: DeckBean[];
}

export interface LobbyPlayer {
	id: number;
	seat: number;
}

export interface Lobby {
	game_id: number;
	state: GameState;
	players: LobbyPlayer[];
}

export interface StateCard {
	id: number;
	bean_id: number;
	bean_name: string;
}

export interface PublicField {
	id: number;
	bean_id: number | null;
	bean_name: string | null;
	cards: StateCard[];
}

export interface PublicPlayer {
	id: number;
	seat: number;
	coins: number;
	fields: PublicField[];
	plant_trade: StateCard[];
}

export interface GameStateEvent {
	revision: number;
	game: Game;
	players: PublicPlayer[];
	deck_count: number;
	hand_changed_for?: number[];
}

export interface MeState {
	id: number;
	seat: number;
	coins: number;
	hand: StateCard[];
}

export interface GameStateResponse {
	revision: number;
	game: Game;
	players: PublicPlayer[];
	deck_count: number;
	me: MeState;
}

export interface HandResponse {
	revision: number;
	hand: StateCard[];
}

export interface CreateGameResponse {
	game: Game;
	player: Player;
	token: string;
}

export interface JoinGameResponse {
	player: Player;
	token: string;
}
