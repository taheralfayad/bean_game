import type {
	CreateGameResponse,
	Game,
	GameStateEvent,
	GameStateResponse,
	HandResponse,
	JoinGameResponse,
	Lobby,
	LobbyPlayer
} from './types';

export interface GameEventHandlers {
	onOpen?: () => void;
	onJoined?: (player: LobbyPlayer) => void;
	onStarted?: (game: Game) => void;
	onState?: (state: GameStateEvent) => void;
}

class Api {
	private baseUrl: string;

	constructor() {
		this.baseUrl = import.meta.env.VITE_API_BASE_URL ?? '/api';
	}

	private async request<T>(path: string, init?: RequestInit): Promise<T> {
		const response = await fetch(`${this.baseUrl}${path}`, init);
		if (!response.ok) {
			let message = `Request failed with status ${response.status}`;
			try {
				const body = await response.json();
				if (typeof body?.error === 'string') {
					message = body.error;
				}
			} catch {
				message = `Request failed with status ${response.status}`;
			}
			throw new Error(message);
		}
		return (await response.json()) as T;
	}

	async createGame(): Promise<CreateGameResponse> {
		return this.request<CreateGameResponse>('/games', { method: 'POST' });
	}

	async joinGame(gameId: number): Promise<JoinGameResponse> {
		return this.request<JoinGameResponse>(`/games/${gameId}/join`, { method: 'POST' });
	}

	async getLobby(gameId: number): Promise<Lobby> {
		return this.request<Lobby>(`/games/${gameId}/lobby`);
	}

	async getGameState(gameId: number, token: string): Promise<GameStateResponse> {
		return this.request<GameStateResponse>(`/games/${gameId}/state`, {
			headers: {
				Authorization: `Bearer ${token}`
			}
		});
	}

	async getHand(gameId: number, token: string): Promise<HandResponse> {
		return this.request<HandResponse>(`/games/${gameId}/hand`, {
			headers: {
				Authorization: `Bearer ${token}`
			}
		});
	}

	async firstPhase(gameId: number, token: string, fieldId: number): Promise<{ current_phase: number }> {
		return this.request<{ current_phase: number }>(
			`/games/${gameId}/phases/first`,
			{
				method: 'POST',
				headers: {
					Authorization: `Bearer ${token}`,
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({ field_id: fieldId })
			}
		);
	}

	async secondPhase(gameId: number, token: string): Promise<{ current_phase: number }> {
		return this.request<{ current_phase: number }>(
			`/games/${gameId}/phases/second`,
			{
				method: 'POST',
				headers: {
					Authorization: `Bearer ${token}`
				}
			}
		);
	}

	async thirdPhasePlant(
		gameId: number,
		token: string,
		cardId: number,
		fieldId: number
	): Promise<{ current_phase: number }> {
		return this.request<{ current_phase: number }>(
			`/games/${gameId}/phases/third/plant`,
			{
				method: 'POST',
				headers: {
					Authorization: `Bearer ${token}`,
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({ card_id: cardId, field_id: fieldId })
			}
		);
	}

	async completeThirdPhase(
		gameId: number,
		token: string
	): Promise<{ current_seat: number; current_phase: number }> {
		return this.request<{ current_seat: number; current_phase: number }>(
			`/games/${gameId}/phases/third/complete`,
			{
				method: 'POST',
				headers: {
					Authorization: `Bearer ${token}`
				}
			}
		);
	}

	subscribeToGame(gameId: number, handlers: GameEventHandlers): () => void {
		const source = new EventSource(`${this.baseUrl}/gameevents/game:${gameId}`);

		source.addEventListener('open', () => handlers.onOpen?.());

		if (handlers.onJoined) {
			const onJoined = handlers.onJoined;
			source.addEventListener('game.player_joined', (event) => {
				onJoined(JSON.parse((event as MessageEvent).data) as LobbyPlayer);
			});
		}

		if (handlers.onStarted) {
			const onStarted = handlers.onStarted;
			source.addEventListener('game.started', (event) => {
				onStarted(JSON.parse((event as MessageEvent).data) as Game);
			});
		}

		if (handlers.onState) {
			const onState = handlers.onState;
			source.addEventListener('game.state', (event) => {
				onState(JSON.parse((event as MessageEvent).data) as GameStateEvent);
			});
		}

		return () => source.close();
	}

	async startGame(gameId: number, token: string): Promise<Game> {
		return this.request<Game>(`/games/${gameId}/start`, {
			method: 'POST',
			headers: {
				Authorization: `Bearer ${token}`
			}
		});
	}
}

export const api = new Api();
