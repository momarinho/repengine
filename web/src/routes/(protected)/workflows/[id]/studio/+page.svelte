<script lang="ts">
	import GraphStudio from '$lib/graph/GraphStudio.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<svelte:head>
	<title>{data.graph?.name || 'Workflow Studio'} | RepEngine</title>
</svelte:head>

{#if data.error || !data.graph}
	<div class="p-8 text-center text-red-400">
		<h2 class="text-xl font-bold mb-2">Error</h2>
		<p>{data.error || 'Failed to load workflow graph.'}</p>
		<a href="/workflows/{data.workflowId}/edit" class="mt-4 inline-block px-4 py-2 bg-slate-800 text-white rounded">
			Back to Routine
		</a>
	</div>
{:else}
	<GraphStudio workflowId={data.workflowId} initialGraph={data.graph} />
{/if}
