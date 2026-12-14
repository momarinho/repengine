<script lang="ts">
	import GraphStudio from '$lib/graph/GraphStudio.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<svelte:head>
	<title>{data.graph?.name || 'Routine Studio'} | RepEngine</title>
</svelte:head>

{#if data.error || !data.graph}
	<div class="min-h-screen bg-background flex items-center justify-center p-8">
		<div class="max-w-md w-full bg-surface-container border border-outline-variant/30 rounded-2xl p-6 text-center">
			<h2 class="font-headline text-xl font-bold text-error mb-2">Error</h2>
			<p class="text-sm text-on-surface-variant mb-6">{data.error || 'Failed to load routine graph.'}</p>
			<a
				href="/dashboard"
				class="inline-flex items-center gap-2 px-4 py-2 bg-primary text-on-primary font-medium rounded-xl hover:opacity-90 transition-opacity"
			>
				Back to Dashboard
			</a>
		</div>
	</div>
{:else}
	<GraphStudio workflowId={data.workflowId} initialGraph={data.graph} />
{/if}
