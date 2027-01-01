<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import BeanCard from "../../lib/BeanCard.svelte";
	import { loadSession, type GameSession } from "../../lib/session";
	import { api } from "../../services/api";
	import type {
		Game,
		GameStateEvent,
		PublicPlayer,
		StateCard
	} from "../../services/types";

	let session = $state<GameSession | null>(null);
	let revision = $state(0);
	let game = $state<Game | null>(null);
	let players = $state<PublicPlayer[]>([]);
	let hand = $state<StateCard[]>([]);
	let handRevision = $state(-1);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let closeEvents: (() => void) | null = null;

	let mePlayer = $derived(players.find((p) => p.id === session?.playerId));
	let coins = $derived(mePlayer?.coins ?? 0);

	function applyPublic(next: {
		revision: number;
		game: Game;
		players: PublicPlayer[];
	}) {
		if (next.revision < revision) {
			return;
		}
		revision = next.revision;
		game = next.game;
		players = next.players;
	}

	function applyHand(nextHand: StateCard[], nextRevision: number) {
		if (nextRevision < handRevision) {
			return;
		}
		hand = nextHand;
		handRevision = nextRevision;
	}

	async function loadState() {
		if (!session) {
			return;
		}
		try {
			const state = await api.getGameState(session.gameId, session.token);
			applyPublic(state);
			applyHand(state.me.hand, state.revision);
			error = null;
		} catch (err) {
			error =
				err instanceof Error ? err.message : "Failed to load game state";
		} finally {
			loading = false;
		}
	}

	async function refreshHand() {
		if (!session) {
			return;
		}
		try {
			const result = await api.getHand(session.gameId, session.token);
			applyHand(result.hand, result.revision);
		} catch (err) {
			error =
				err instanceof Error ? err.message : "Failed to refresh hand";
		}
	}

	function handleState(state: GameStateEvent) {
		applyPublic(state);
		if (session && state.hand_changed_for?.includes(session.playerId)) {
			refreshHand();
		}
	}

	onMount(() => {
		const saved = loadSession();
		if (!saved) {
			goto("/");
			return;
		}
		session = saved;
		closeEvents = api.subscribeToGame(saved.gameId, {
			onOpen: () => loadState(),
			onState: handleState
		});
		loadState();
		return () => closeEvents?.();
	});
</script>

<div
	class="relative min-h-screen overflow-hidden bg-cover bg-center"
	style="background-image: url('/images/farm.jpg')"
>
	<div class="absolute inset-0 bg-black/40"></div>

	{#if loading && !game}
		<div class="relative flex min-h-screen items-center justify-center p-8">
			<p class="text-lg text-amber-50">Loading game...</p>
		</div>
	{:else if error && !game}
		<div class="relative flex min-h-screen flex-col items-center justify-center gap-4 p-8">
			<p class="text-red-200">{error}</p>
			<button
				class="cursor-pointer rounded-xl bg-amber-700 px-6 py-3 font-bold text-white transition hover:bg-amber-600"
				onclick={loadState}
			>
				Retry
			</button>
		</div>
	{:else if game}
		<div class="relative flex min-h-screen flex-col">
			<header class="flex justify-end p-4 sm:p-6">
				<div
					class="flex items-center gap-2 rounded-full bg-amber-50/95 px-4 py-2 text-lg font-bold text-amber-900 shadow-lg"
				>
					<span
						class="flex h-6 w-6 items-center justify-center rounded-full bg-yellow-400 text-xs font-bold text-yellow-900 shadow-inner"
						>●</span
					>
					<span>{coins}</span>
				</div>
			</header>

			<main class="flex flex-1 items-center justify-center"></main>

			<footer class="w-full pb-6">
				{#if error}
					<p class="mb-2 text-center text-sm text-red-200">{error}</p>
				{/if}
				<div class="w-full overflow-x-auto px-4">
					<div class="mx-auto flex w-max min-w-full justify-center gap-2">
						{#each hand as card (card.id)}
							<BeanCard {card} />
						{/each}
					</div>
				</div>
			</footer>
		</div>
	{/if}
</div>
