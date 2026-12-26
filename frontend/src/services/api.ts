import type { CreateGameResponse, Game, JoinGameResponse } from './types';

class Api {
	private baseUrl: string;

	constructor() {
		this.baseUrl = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';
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
