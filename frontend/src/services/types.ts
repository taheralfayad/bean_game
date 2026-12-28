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

export interface CreateGameResponse {
	game: Game;
	player: Player;
	token: string;
}

export interface JoinGameResponse {
	player: Player;
	token: string;
}
