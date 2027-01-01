export interface GameSession {
	gameId: number;
	playerId: number;
	token: string;
}

const storageKey = 'bean_game_session';

export function saveSession(session: GameSession) {
	sessionStorage.setItem(storageKey, JSON.stringify(session));
}

export function loadSession(): GameSession | null {
	const raw = sessionStorage.getItem(storageKey);
	if (!raw) {
		return null;
	}

	try {
		const parsed = JSON.parse(raw) as Partial<GameSession>;
		if (
			typeof parsed.gameId !== 'number' ||
			typeof parsed.playerId !== 'number' ||
			typeof parsed.token !== 'string'
		) {
			return null;
		}
		return {
			gameId: parsed.gameId,
			playerId: parsed.playerId,
			token: parsed.token
		};
	} catch {
		return null;
	}
}
