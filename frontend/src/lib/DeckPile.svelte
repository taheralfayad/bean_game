<script lang="ts">
	let {
		count,
		canDraw,
		drawing,
		onDraw
	}: {
		count: number;
		canDraw: boolean;
		drawing: boolean;
		onDraw: () => void;
	} = $props();
</script>

<button
	type="button"
	class={`flex flex-col items-center gap-2 ${canDraw ? 'cursor-pointer' : 'cursor-default'}`}
	disabled={!canDraw || drawing}
	onclick={onDraw}
	aria-label={`Deck, ${count} cards remaining`}
>
	<div class={`relative h-28 w-20 transition ${canDraw ? 'hover:-translate-y-1' : ''}`}>
		<div
			class="absolute inset-0 translate-x-2 translate-y-2 rounded-xl border-2 border-amber-200/40 bg-amber-900/70"
		></div>
		<div
			class="absolute inset-0 translate-x-1 translate-y-1 rounded-xl border-2 border-amber-200/50 bg-amber-800"
		></div>
		<div
			class={`relative flex h-full w-full flex-col items-center justify-center gap-1 rounded-xl border-2 bg-amber-600 shadow-lg ${
				canDraw ? 'border-green-300 shadow-[0_0_24px_rgba(74,222,128,0.55)]' : 'border-amber-300/80'
			}`}
		>
			<span class="text-[10px] font-bold uppercase tracking-widest text-amber-100/80">
				Deck
			</span>
			<span class="text-2xl font-bold text-white">{count}</span>
			<span class="text-[10px] font-semibold uppercase tracking-wide text-amber-100/70">
				cards
			</span>
		</div>
	</div>
	<span class="text-xs font-bold uppercase tracking-wide text-amber-100">
		{drawing ? 'Drawing...' : canDraw ? 'Draw 2 cards' : 'Deck'}
	</span>
</button>
