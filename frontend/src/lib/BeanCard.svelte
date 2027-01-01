<script lang="ts">
	import type { StateCard } from '../services/types';

	let { card }: { card: StateCard } = $props();

	const palette: Record<string, { bg: string; text: string; ring: string }> = {
		'Blue Bean': { bg: '#2563eb', text: '#eff6ff', ring: '#bfdbfe' },
		'Chili Bean': { bg: '#dc2626', text: '#fef2f2', ring: '#fecaca' },
		'Stink Bean': { bg: '#4d7c0f', text: '#f7fee7', ring: '#d9f99d' },
		'Green Bean': { bg: '#16a34a', text: '#f0fdf4', ring: '#bbf7d0' },
		'Soy Bean': { bg: '#ca8a04', text: '#fefce8', ring: '#fef08a' },
		'Black-eyed Bean': { bg: '#57534e', text: '#fafaf9', ring: '#e7e5e4' },
		'Red Bean': { bg: '#b91c1c', text: '#fef2f2', ring: '#fecaca' },
		'Garden Bean': { bg: '#15803d', text: '#f0fdf4', ring: '#bbf7d0' },
		'Coffee Bean': { bg: '#78350f', text: '#fef3c7', ring: '#fcd34d' },
		'Wax Bean': { bg: '#eab308', text: '#422006', ring: '#fef08a' },
		'Cocoa Bean': { bg: '#7c2d12', text: '#fff7ed', ring: '#fed7aa' }
	};

	let colors = $derived(
		palette[card.bean_name] ?? { bg: '#b45309', text: '#fffbeb', ring: '#fde68a' }
	);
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
