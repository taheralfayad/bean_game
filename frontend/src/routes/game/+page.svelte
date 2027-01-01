<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import BeanCard from "../../lib/BeanCard.svelte";
	import DeckPile from "../../lib/DeckPile.svelte";
	import FieldModal from "../../lib/FieldModal.svelte";
	import FieldPile from "../../lib/FieldPile.svelte";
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
	let deckCount = $state(0);
	let hand = $state<StateCard[]>([]);
	let handRevision = $state(-1);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let closeEvents: (() => void) | null = null;

	let mePlayer = $derived(players.find((p) => p.id === session?.playerId));
	let coins = $derived(mePlayer?.coins ?? 0);
	let isMyTurn = $derived(
		game !== null && mePlayer !== undefined && game.current_seat === mePlayer.seat
	);
	let selectedFieldId = $state<number | null>(null);
	let planting = $state(false);
	let drawing = $state(false);
	let endingPhase = $state(false);
	let selectedField = $derived(
		mePlayer?.fields.find((field) => field.id === selectedFieldId) ?? null
	);
	let selectedFieldIndex = $derived(
		mePlayer?.fields.findIndex((field) => field.id === selectedFieldId) ?? -1
	);
	let firstCard = $derived(hand[0]);
	let canPlant = $derived(
		selectedField !== null &&
			selectedField.bean_id === null &&
			isMyTurn &&
			game?.state === "started" &&
			game.current_phase === 1 &&
			hand.length > 0
	);
	let canDraw = $derived(
		isMyTurn &&
			game?.state === "started" &&
			game.current_phase === 2 &&
			deckCount >= 2
	);
	let drawnCards = $derived(mePlayer?.plant_trade ?? []);
	let canPlantDrawn = $derived(
		isMyTurn && game?.state === "started" && game.current_phase === 3
	);
	let inTradePlantPhase = $derived(
		isMyTurn && game?.state === "started" && game.current_phase === 3
	);
	let canEndPhase = $derived(inTradePlantPhase && drawnCards.length === 0);

	function applyPublic(next: {
		revision: number;
		game: Game;
		players: PublicPlayer[];
		deck_count: number;
	}) {
		if (next.revision < revision) {
			return;
		}
		revision = next.revision;
		game = next.game;
		players = next.players;
		deckCount = next.deck_count;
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

	async function endTradePlantPhase() {
		if (!session || !canEndPhase || endingPhase) {
			return;
		}
		endingPhase = true;
		error = null;
		try {
			await api.completeThirdPhase(session.gameId, session.token);
			await loadState();
		} catch (err) {
			error =
				err instanceof Error ? err.message : "Failed to end phase";
		} finally {
			endingPhase = false;
		}
	}

	async function drawTwo() {
		if (!session || !canDraw || drawing) {
			return;
		}
		drawing = true;
		error = null;
		try {
			await api.secondPhase(session.gameId, session.token);
			await loadState();
		} catch (err) {
			error =
				err instanceof Error ? err.message : "Failed to draw cards";
		} finally {
			drawing = false;
		}
	}

	async function plantDrawnCard(cardId: number) {
		if (!session || !selectedField || !canPlantDrawn) {
			return;
		}
		planting = true;
		error = null;
		try {
			await api.thirdPhasePlant(
				session.gameId,
				session.token,
				cardId,
				selectedField.id
			);
			await loadState();
		} catch (err) {
			error = err instanceof Error ? err.message : "Failed to plant bean";
		} finally {
			planting = false;
		}
	}

	async function plantInField() {
		if (!session || !selectedField || !canPlant) {
			return;
		}
		planting = true;
		error = null;
		try {
			await api.firstPhase(
				session.gameId,
				session.token,
				selectedField.id
			);
			selectedFieldId = null;
			await loadState();
		} catch (err) {
			error = err instanceof Error ? err.message : "Failed to plant bean";
		} finally {
			planting = false;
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
			<header class="flex items-center justify-between p-4 sm:p-6">
				<div>
					{#if isMyTurn}
						<div
							class="flex items-center gap-2 rounded-full bg-green-600/95 px-4 py-2 text-sm font-bold uppercase tracking-wide text-white shadow-lg"
						>
							<span class="h-2.5 w-2.5 rounded-full bg-green-200"></span>
							Your turn
						</div>
					{/if}
				</div>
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

			<main
				class="flex flex-1 flex-col items-center justify-end gap-5 px-4 pb-4"
			>
				<div class="flex items-end justify-center gap-8">
					<DeckPile
						count={deckCount}
						{canDraw}
						{drawing}
						onDraw={drawTwo}
					/>

					{#if mePlayer && mePlayer.plant_trade.length > 0}
						<div class="flex flex-col items-center gap-2">
							<p
								class="text-xs font-semibold uppercase tracking-widest text-amber-100/80"
							>
								Drawn cards
							</p>
							<div class="flex gap-2">
								{#each mePlayer.plant_trade as card (card.id)}
									<BeanCard {card} />
								{/each}
							</div>
							{#if canPlantDrawn}
								<p class="text-[11px] text-amber-100/70">
									Click a field to plant
								</p>
							{/if}
						</div>
					{/if}
				</div>

				{#if mePlayer}
					<p
						class="mb-2 text-xs font-semibold uppercase tracking-widest text-amber-100/80"
					>
						Your fields
					</p>
					<div class="flex flex-wrap items-center justify-center gap-4">
						{#each mePlayer.fields as field, index (field.id)}
							<FieldPile
								{field}
								{index}
								onOpen={(fieldId) => (selectedFieldId = fieldId)}
							/>
						{/each}
					</div>
				{/if}

				{#if inTradePlantPhase}
					<div class="flex flex-col items-center gap-1">
						<button
							type="button"
							class="cursor-pointer rounded-xl bg-amber-700 px-6 py-3 font-bold text-white shadow-lg transition hover:bg-amber-600 disabled:cursor-not-allowed disabled:opacity-50"
							onclick={endTradePlantPhase}
							disabled={!canEndPhase || endingPhase}
						>
							{endingPhase
								? "Ending phase..."
								: "End trade & plant phase"}
						</button>
						{#if drawnCards.length > 0}
							<p class="text-xs text-amber-100/70">
								Plant your drawn cards before ending the phase.
							</p>
						{/if}
					</div>
				{/if}
			</main>

			<footer class="w-full pb-6">
				{#if error}
					<p class="mb-2 text-center text-sm text-red-200">{error}</p>
				{/if}
				<div class="w-full overflow-x-auto px-4 py-3">
					<div
						class="mx-auto flex w-max min-w-full justify-center gap-2 rounded-2xl transition-shadow"
						class:shadow-[0_0_36px_rgba(74,222,128,0.55)]={isMyTurn}
					>
						{#each hand as card (card.id)}
							<BeanCard {card} />
						{/each}
					</div>
				</div>
			</footer>
		</div>

		{#if selectedField && selectedFieldIndex >= 0}
			<FieldModal
				field={selectedField}
				index={selectedFieldIndex}
				{firstCard}
				{canPlant}
				phase={game.current_phase}
				{drawnCards}
				{canPlantDrawn}
				{planting}
				onClose={() => (selectedFieldId = null)}
				onPlant={plantInField}
				onPlantDrawn={plantDrawnCard}
			/>
		{/if}
	{/if}
</div>
