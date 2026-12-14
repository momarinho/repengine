<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { onMount } from 'svelte';

	onMount(() => {
		const id = $page.params.id;
		goto(`/workflows/${id}/edit`, { replaceState: true });
	});
</script>

<div class="min-h-screen bg-background flex items-center justify-center p-8">
	<p class="text-on-surface-variant text-sm">Redirecting to Routine Studio...</p>
</div>
