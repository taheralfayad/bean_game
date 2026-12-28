<script lang="ts">
    import { goto } from "$app/navigation";
</script>

<div
    class="relative flex min-h-screen items-center justify-center bg-cover bg-center"
    style="background-image: url('/images/farm.jpg')"
>
    <div class="absolute inset-0 bg-black/40"></div>
    <div class="relative flex flex-col gap-6">
        <button
            class="w-64 cursor-pointer rounded-xl bg-amber-700 px-8 py-4 text-2xl font-bold text-white shadow-lg transition hover:bg-amber-600 focus:outline-none focus:ring-4 focus:ring-amber-300"
            onclick={() => goto("/start")}
        >
            Create Game
        </button>
        <button
            class="w-64 cursor-pointer rounded-xl bg-green-700 px-8 py-4 text-2xl font-bold text-white shadow-lg transition hover:bg-green-600 focus:outline-none focus:ring-4 focus:ring-green-300"
            onclick={() => goto("/join")}
        >
            Join Game
        </button>
    </div>
</div>
