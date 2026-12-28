<script lang="ts">
	import type { LobbyPlayer } from '../services/types';

	let {
		players,
		selfPlayerId
	}: { players: LobbyPlayer[]; selfPlayerId: number } = $props();
</script>

<div class="flex w-72 flex-col gap-3 rounded-xl bg-white p-6 text-amber-900 shadow">
	<h2 class="text-lg font-semibold">Players ({players.length})</h2>
	{#if players.length === 0}
		<p class="text-sm text-amber-700">Waiting for players...</p>
	{:else}
		<ul class="flex flex-col gap-2">
			{#each players as player (player.id)}
				<li class="flex items-center justify-between rounded-lg bg-amber-50 px-3 py-2">
					<span>Player #{player.id}</span>
					<span class="flex items-center gap-2 text-sm text-amber-700">
						Seat {player.seat}
						{#if player.id === selfPlayerId}
							<span class="rounded-full bg-amber-700 px-2 py-0.5 text-xs font-semibold text-white">You</span>
						{/if}
					</span>
				</li>
			{/each}
		</ul>
	{/if}
</div>
