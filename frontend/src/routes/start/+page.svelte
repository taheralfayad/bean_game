<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import Lobby from "../../lib/Lobby.svelte";
	import { api } from "../../services/api";
	import type {
		CreateGameResponse,
		Game,
		LobbyPlayer
	} from "../../services/types";

	let created = $state<CreateGameResponse | null>(null);
	let started = $state<Game | null>(null);
	let lobbyPlayers = $state<LobbyPlayer[]>([]);
	let loading = $state(true);
	let starting = $state(false);
	let error = $state<string | null>(null);
	let closeEvents: (() => void) | null = null;

	function upsertPlayer(player: LobbyPlayer) {
		if (lobbyPlayers.some((p) => p.id === player.id)) {
			return;
		}
		lobbyPlayers = [...lobbyPlayers, player].sort((a, b) => a.seat - b.seat);
	}

	async function refreshLobby(gameId: number) {
		try {
			const lobby = await api.getLobby(gameId);
			lobbyPlayers = lobby.players;
			error = null;
		} catch (err) {
			error = err instanceof Error ? err.message : "Failed to load lobby";
		}
	}

	async function createLobby() {
		loading = true;
		error = null;
		started = null;
		lobbyPlayers = [];
		try {
			const response = await api.createGame();
			created = response;
			lobbyPlayers = [
				{ id: response.player.id, seat: response.player.seat }
			];
			closeEvents?.();
			closeEvents = api.subscribeToGame(response.game.id, {
				onOpen: () => refreshLobby(response.game.id),
				onJoined: upsertPlayer,
				onStarted: (game) => {
					started = game;
				}
			});
			await refreshLobby(response.game.id);
		} catch (err) {
			created = null;
			error =
				err instanceof Error ? err.message : "Failed to create game";
		} finally {
			loading = false;
		}
	}

	async function startGame() {
		if (!created || starting) {
			return;
		}
		starting = true;
		error = null;
		try {
			started = await api.startGame(created.game.id, created.token);
			closeEvents?.();
			closeEvents = null;
		} catch (err) {
			error = err instanceof Error ? err.message : "Failed to start game";
		} finally {
			starting = false;
		}
	}

	onMount(() => {
		createLobby();
		return () => closeEvents?.();
	});
</script>

<div
	class="flex min-h-screen flex-col items-center justify-center gap-6 bg-amber-50 p-8"
>
	<h1 class="text-3xl font-bold text-amber-900">Start Game</h1>

	{#if loading}
		<p class="text-amber-800">Creating game...</p>
	{:else if error && !created}
		<p class="text-red-700">{error}</p>
		<button
			class="cursor-pointer rounded-xl bg-amber-700 px-6 py-3 font-bold text-white transition hover:bg-amber-600"
			onclick={createLobby}
		>
			Try Again
		</button>
	{:else if created}
		<div
			class="flex flex-col items-center gap-2 rounded-xl bg-white p-6 text-amber-900 shadow"
		>
			<p class="text-lg font-semibold">Game #{created.game.id}</p>
			<p>
				You are player #{created.player.id} (seat {created.player.seat})
			</p>
			<p class="text-sm text-amber-700">
				Share the game ID with other players so they can join.
			</p>
		</div>

		<Lobby players={lobbyPlayers} selfPlayerId={created.player.id} />

		{#if error}
			<p class="text-red-700">{error}</p>
		{/if}

		{#if started}
			<div
				class="flex flex-col items-center gap-1 rounded-xl bg-green-100 p-6 text-green-900 shadow"
			>
				<p class="text-lg font-semibold">Game #{started.id} started</p>
				<p>
					Phase {started.current_phase}, seat {started.current_seat}
				</p>
			</div>
		{:else}
			<button
				class="w-64 cursor-pointer rounded-xl bg-amber-700 px-8 py-4 text-2xl font-bold text-white shadow-lg transition hover:bg-amber-600 disabled:cursor-not-allowed disabled:opacity-60"
				onclick={startGame}
				disabled={starting}
			>
				{starting ? "Starting..." : "Start Game"}
			</button>
		{/if}
	{/if}

	<button class="text-amber-800 underline" onclick={() => goto("/")}
		>Back to Main Menu</button
	>
</div>
