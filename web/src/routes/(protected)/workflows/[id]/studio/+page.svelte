<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	onMount(() => {
		goto(`/workflows/${data.workflowId}/edit`, { replaceState: true });
	});
</script>

<div class="min-h-screen bg-surface-dark flex items-center justify-center p-8">
	<p class="text-text-muted text-sm">Redirecting to Routine Studio...</p>
</div>
