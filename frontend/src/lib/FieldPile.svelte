<script lang="ts">
	import { beanColors } from './beans';
	import type { PublicField } from '../services/types';

	let {
		field,
		index,
		onOpen
	}: {
		field: PublicField;
		index: number;
		onOpen: (fieldId: number) => void;
	} = $props();

	let colors = $derived(beanColors(field.bean_name));
	let isEmpty = $derived(field.bean_id === null);
</script>

<button
	type="button"
	class={`relative flex h-40 w-48 cursor-pointer flex-col items-center justify-center gap-3 rounded-2xl border-2 p-4 text-left shadow-xl backdrop-blur-sm transition hover:scale-[1.02] hover:border-amber-100 ${
		isEmpty ? 'border-dashed border-amber-200/80 bg-black/40' : ''
	}`}
	style={isEmpty
		? undefined
		: `background-color: ${colors.bg}44; border-color: ${colors.ring};`}
	onclick={() => onOpen(field.id)}
>
	<span
		class="absolute left-3 top-2 text-[10px] font-bold uppercase tracking-widest text-amber-100/70"
	>
		Field {index + 1}
	</span>

	{#if field.bean_name}
		<p class="mt-2 text-lg font-bold text-white">{field.bean_name}</p>
		<div class="flex -space-x-3">
			{#each field.cards as card (card.id)}
				<div
					class="h-14 w-10 rounded-md border-2 shadow"
					style="background-color: {colors.bg}; border-color: {colors.ring};"
					title={card.bean_name}
				></div>
			{/each}
		</div>
		<p class="text-xs font-semibold text-amber-100">
			{field.cards.length}
			{field.cards.length === 1 ? 'card' : 'cards'}
		</p>
	{:else}
		<span class="mt-2 text-3xl text-amber-200/70">+</span>
		<p class="text-sm font-bold text-amber-50">Empty field</p>
		<p class="text-xs text-amber-100/70">Click to plant</p>
	{/if}
</button>
