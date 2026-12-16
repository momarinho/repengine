<script lang="ts">
	import { computeMinimapBounds, computeViewportRect, minimapPointToPan } from './minimap';
	import type { GraphNode } from './types';

	interface Props {
		nodes: GraphNode[];
		selectedNodeIds: Set<string>;
		collapsedDayIds: Set<string>;
		panX: number;
		panY: number;
		zoom: number;
		canvasWidth: number;
		canvasHeight: number;
		getNodeWidth: (node: GraphNode) => number;
		getNodeHeight: (node: GraphNode) => number;
		onPanTo: (panX: number, panY: number) => void;
		onClose: () => void;
	}

	let {
		nodes,
		selectedNodeIds,
		collapsedDayIds,
		panX,
		panY,
		zoom,
		canvasWidth,
		canvasHeight,
		getNodeWidth,
		getNodeHeight,
		onPanTo,
		onClose
	}: Props = $props();

	const MAP_W = 176;
	const MAP_H = 112;

	let svgEl = $state<SVGSVGElement | null>(null);
	let isDragging = false;

	const effectiveHeight = (n: GraphNode) =>
		n.type === 'dayBlock' && collapsedDayIds.has(n.id) ? 168 : getNodeHeight(n);

	const collapsedDayKeys = $derived.by(() => {
		const keys = new Set<string>();
		for (const n of nodes) {
			if (n.type === 'dayBlock' && collapsedDayIds.has(n.id)) {
				keys.add(n.id);
				if (n.data?.day_id) keys.add(String(n.data.day_id));
			}
		}
		return keys;
	});

	const visibleNodes = $derived(
		nodes.filter((n) => n.type === 'dayBlock' || !n.parentId || !collapsedDayKeys.has(n.parentId))
	);

	const bounds = $derived(computeMinimapBounds(visibleNodes, getNodeWidth, effectiveHeight, MAP_W, MAP_H, 8));
	const viewportRect = $derived(computeViewportRect(bounds, panX, panY, zoom, canvasWidth, canvasHeight));

	function panFromClientCoords(clientX: number, clientY: number) {
		if (!svgEl) return;
		const rect = svgEl.getBoundingClientRect();
		const localX = clientX - rect.left;
		const localY = clientY - rect.top;
		const next = minimapPointToPan(bounds, localX, localY, zoom, canvasWidth, canvasHeight);
		onPanTo(next.panX, next.panY);
	}

	function handleMouseDown(e: MouseEvent) {
		e.stopPropagation();
		e.preventDefault();
		isDragging = true;
		panFromClientCoords(e.clientX, e.clientY);

		const onMove = (ev: MouseEvent) => {
			if (!isDragging) return;
			panFromClientCoords(ev.clientX, ev.clientY);
		};
		const onUp = () => {
			isDragging = false;
			window.removeEventListener('mousemove', onMove);
			window.removeEventListener('mouseup', onUp);
		};
		window.addEventListener('mousemove', onMove);
		window.addEventListener('mouseup', onUp);
	}
</script>

<div
	class="absolute bottom-4 right-4 bg-surface-container-low/95 backdrop-blur-md border border-outline-variant/30 rounded-2xl shadow-2xl z-20 overflow-hidden select-none animate-fade-in"
	onmousedown={(e) => e.stopPropagation()}
	onwheel={(e) => e.stopPropagation()}
	role="region"
	aria-label="Graph Minimap"
>
	<div class="px-2.5 py-1 border-b border-outline-variant/20 flex items-center justify-between bg-surface-container/70">
		<span class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant flex items-center gap-1">
			<span class="material-symbols-outlined text-xs text-secondary">map</span>
			Minimap
		</span>
		<button
			type="button"
			class="text-[10px] text-on-surface-variant hover:text-on-surface px-1"
			onclick={onClose}
			title="Hide Minimap (M)"
		>
			✕
		</button>
	</div>

	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<svg
		bind:this={svgEl}
		width={MAP_W}
		height={MAP_H}
		class="block cursor-crosshair bg-surface-container-lowest/70"
		onmousedown={handleMouseDown}
	>
		{#each visibleNodes.filter((n) => n.type === 'dayBlock') as day (day.id)}
			{@const x = bounds.offsetX + (day.position.x - bounds.minX) * bounds.scale}
			{@const y = bounds.offsetY + (day.position.y - bounds.minY) * bounds.scale}
			{@const w = Math.max(4, getNodeWidth(day) * bounds.scale)}
			{@const h = Math.max(4, effectiveHeight(day) * bounds.scale)}
			<rect
				{x}
				{y}
				width={w}
				height={h}
				rx="2"
				fill="color-mix(in srgb, var(--color-secondary) 12%, transparent)"
				stroke="color-mix(in srgb, var(--color-secondary) 45%, transparent)"
				stroke-width="1"
				stroke-dasharray="2"
			/>
		{/each}

		{#each visibleNodes.filter((n) => n.type !== 'dayBlock') as node (node.id)}
			{@const x = bounds.offsetX + (node.position.x - bounds.minX) * bounds.scale}
			{@const y = bounds.offsetY + (node.position.y - bounds.minY) * bounds.scale}
			{@const w = Math.max(3, getNodeWidth(node) * bounds.scale)}
			{@const h = Math.max(2.5, getNodeHeight(node) * bounds.scale)}
			{@const isSel = selectedNodeIds.has(node.id)}
			<rect
				{x}
				{y}
				width={w}
				height={h}
				rx="1"
				fill={isSel ? 'var(--color-primary)' : node.type === 'start' ? 'var(--color-tertiary)' : 'var(--color-outline-variant)'}
				opacity={isSel ? 1 : 0.8}
			/>
		{/each}

		<rect
			x={viewportRect.x}
			y={viewportRect.y}
			width={viewportRect.width}
			height={viewportRect.height}
			rx="2"
			fill="color-mix(in srgb, var(--color-primary) 10%, transparent)"
			stroke="var(--color-primary)"
			stroke-width="1.25"
		/>
	</svg>
</div>
