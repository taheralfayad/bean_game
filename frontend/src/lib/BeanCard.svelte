<script lang="ts">
	import { beanColors } from './beans';
	import type { StateCard } from '../services/types';

	let { card }: { card: StateCard } = $props();

	let colors = $derived(beanColors(card.bean_name));
</script>

<div
	class="flex h-28 w-20 shrink-0 select-none flex-col items-center justify-between rounded-xl border-2 p-2 shadow-lg"
	style="background-color: {colors.bg}; color: {colors.text}; border-color: {colors.ring};"
>
	<span class="h-3 w-3 rounded-full bg-white/40"></span>
	<span class="text-center text-sm font-bold leading-tight">{card.bean_name}</span>
	<span class="text-[10px] font-semibold uppercase tracking-wide opacity-70"
		>Bean {card.bean_id}</span
	>
</div>
