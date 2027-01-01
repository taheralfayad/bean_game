<script lang="ts">
	import { onDestroy } from "svelte";
	import { goto } from "$app/navigation";
	import Lobby from "../../lib/Lobby.svelte";
	import { saveSession } from "../../lib/session";
	import { api } from "../../services/api";
	import type { JoinGameResponse, LobbyPlayer } from "../../services/types";

	let gameId = $state("");
	let joining = $state(false);
	let error = $state<string | null>(null);
	let joined = $state<JoinGameResponse | null>(null);
	let lobbyPlayers = $state<LobbyPlayer[]>([]);
	let closeEvents: (() => void) | null = null;
	let navigating = false;

	function enterGame() {
		if (navigating) {
			return;
		}
		navigating = true;
		closeEvents?.();
		closeEvents = null;
		goto("/game");
	}

	function upsertPlayer(player: LobbyPlayer) {
		if (lobbyPlayers.some((p) => p.id === player.id)) {
			return;
		}
		lobbyPlayers = [...lobbyPlayers, player].sort((a, b) => a.seat - b.seat);
	}

	async function refreshLobby(id: number) {
		try {
			const lobby = await api.getLobby(id);
			lobbyPlayers = lobby.players;
			error = null;
		} catch (err) {
			error = err instanceof Error ? err.message : "Failed to load lobby";
		}
	}

	async function joinGame(event: SubmitEvent) {
		event.preventDefault();
		const id = Number(gameId);
		if (!Number.isInteger(id) || id <= 0) {
			error = "Enter a valid game ID";
			return;
		}
		joining = true;
		error = null;
		joined = null;
		lobbyPlayers = [];
		try {
			const response = await api.joinGame(id);
			joined = response;
			saveSession({
				gameId: id,
				playerId: response.player.id,
				token: response.token
			});
			lobbyPlayers = [
				{ id: response.player.id, seat: response.player.seat }
			];
			closeEvents?.();
			closeEvents = api.subscribeToGame(id, {
				onOpen: () => refreshLobby(id),
				onJoined: upsertPlayer,
				onStarted: () => enterGame()
			});
			await refreshLobby(id);
		} catch (err) {
			error = err instanceof Error ? err.message : "Failed to join game";
		} finally {
			joining = false;
		}
	}

	onDestroy(() => closeEvents?.());
</script>

<div
	class="flex min-h-screen flex-col items-center justify-center gap-6 bg-amber-50 p-8"
>
	<h1 class="text-3xl font-bold text-amber-900">Join Game</h1>

	{#if joined}
		<div
			class="flex flex-col items-center gap-2 rounded-xl bg-green-100 p-6 text-green-900 shadow"
		>
			<p class="text-lg font-semibold">
				Joined game as player #{joined.player.id}
			</p>
			<p>Seat {joined.player.seat}</p>
		</div>

		<Lobby players={lobbyPlayers} selfPlayerId={joined.player.id} />

		{#if error}
			<p class="text-red-700">{error}</p>
		{/if}

		<p class="text-amber-800">Waiting for the host to start the game.</p>
	{:else}
		<form class="flex flex-col items-center gap-4" onsubmit={joinGame}>
			<label class="flex flex-col gap-2 text-amber-900">
				<span class="font-semibold">Game ID</span>
				<input
					class="w-64 rounded-lg border border-amber-300 bg-white px-4 py-2 text-amber-900 focus:outline-none focus:ring-2 focus:ring-amber-400"
					type="text"
					inputmode="numeric"
					bind:value={gameId}
					placeholder="Enter game ID"
				/>
			</label>

			{#if error}
				<p class="text-red-700">{error}</p>
			{/if}

			<button
				class="w-64 cursor-pointer rounded-xl bg-green-700 px-8 py-4 text-2xl font-bold text-white shadow-lg transition hover:bg-green-600 disabled:cursor-not-allowed disabled:opacity-60"
				type="submit"
				disabled={joining}
			>
				{joining ? "Joining..." : "Join Game"}
			</button>
		</form>
	{/if}

	<button class="text-amber-800 underline" onclick={() => goto("/")}
		>Back to Main Menu</button
	>
</div>
