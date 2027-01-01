<script lang="ts">
	import BeanCard from './BeanCard.svelte';
	import { beanColors } from './beans';
	import type { Phase, PublicField, StateCard } from '../services/types';

	let {
		field,
		index,
		firstCard,
		canPlant,
		phase,
		drawnCards,
		canPlantDrawn,
		planting,
		onClose,
		onPlant,
		onPlantDrawn
	}: {
		field: PublicField;
		index: number;
		firstCard: StateCard | undefined;
		canPlant: boolean;
		phase: Phase;
		drawnCards: StateCard[];
		canPlantDrawn: boolean;
		planting: boolean;
		onClose: () => void;
		onPlant: () => void;
		onPlantDrawn: (cardId: number) => void;
	} = $props();

	let colors = $derived(beanColors(field.bean_name));
	let isEmpty = $derived(field.bean_id === null);
	let plantableDrawn = $derived(
		canPlantDrawn
			? drawnCards.filter(
					(card) => field.bean_id === null || field.bean_id === card.bean_id
				)
			: []
	);
</script>

<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
	<button
		type="button"
		class="absolute inset-0 cursor-default"
		aria-label="Close field"
		onclick={onClose}
	></button>
	<div
		class="relative z-10 flex w-full max-w-md flex-col gap-4 rounded-2xl border border-amber-200/30 bg-stone-900/95 p-6 text-amber-50 shadow-2xl"
		role="dialog"
		aria-modal="true"
		aria-label={`Field ${index + 1}`}
		tabindex="-1"
	>
		<div class="flex items-start justify-between gap-4">
			<div>
				<p class="text-xs font-bold uppercase tracking-widest text-amber-200/70">
					Field {index + 1}
				</p>
				<h2 class="text-2xl font-bold text-white">
					{field.bean_name ?? 'Empty field'}
				</h2>
			</div>
			<button
				type="button"
				class="cursor-pointer rounded-lg px-2 py-1 text-xl text-amber-100/70 transition hover:bg-white/10 hover:text-white"
				onclick={onClose}
				aria-label="Close field"
			>
				×
			</button>
		</div>

		{#if isEmpty}
			<div
				class="flex flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed border-amber-200/40 bg-black/20 p-8"
			>
				<p class="text-sm text-amber-100/80">This field is empty.</p>
				{#if firstCard}
					<p class="text-sm">
						Next card:
						<span class="font-bold" style="color: {beanColors(firstCard.bean_name).ring};"
							>{firstCard.bean_name}</span
						>
					</p>
				{/if}
			</div>
		{:else}
			<div class="flex flex-col gap-3">
				<div class="flex flex-wrap gap-2">
					{#each field.cards as card (card.id)}
						<BeanCard {card} />
					{/each}
				</div>
				<p class="text-sm text-amber-100/80">
					{field.cards.length}
					{field.cards.length === 1 ? 'card' : 'cards'} planted
				</p>
			</div>
		{/if}

		{#if plantableDrawn.length > 0}
			<div class="flex flex-col gap-2">
				<p class="text-xs font-bold uppercase tracking-widest text-amber-200/70">
					Plant a drawn card
				</p>
				{#each plantableDrawn as card (card.id)}
					<button
						type="button"
						class="w-full cursor-pointer rounded-xl bg-green-700 px-5 py-3 font-bold text-white transition hover:bg-green-600 disabled:cursor-not-allowed disabled:opacity-60"
						onclick={() => onPlantDrawn(card.id)}
						disabled={planting}
					>
						{planting ? 'Planting...' : `Plant ${card.bean_name} here`}
					</button>
				{/each}
			</div>
		{:else if canPlantDrawn && drawnCards.length > 0}
			<p class="text-center text-xs text-amber-100/60">
				Your drawn cards don’t match this field.
			</p>
		{/if}

		{#if canPlant && firstCard}
			<button
				type="button"
				class="w-full cursor-pointer rounded-xl bg-green-700 px-5 py-3 font-bold text-white transition hover:bg-green-600 disabled:cursor-not-allowed disabled:opacity-60"
				onclick={onPlant}
				disabled={planting}
			>
				{planting ? 'Planting...' : `Plant ${firstCard.bean_name}`}
			</button>
		{:else if isEmpty && phase === 1}
			<p class="text-center text-xs text-amber-100/60">
				You can plant here during phase 1 of your turn.
			</p>
		{/if}
	</div>
</div>
