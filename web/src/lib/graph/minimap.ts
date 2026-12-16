import type { GraphNode } from './types.ts';

export interface MinimapBounds {
	minX: number;
	minY: number;
	width: number;
	height: number;
	scale: number;
	offsetX: number;
	offsetY: number;
}

export interface MinimapViewportRect {
	x: number;
	y: number;
	width: number;
	height: number;
}

export function computeMinimapBounds(
	nodes: GraphNode[],
	getWidth: (n: GraphNode) => number,
	getHeight: (n: GraphNode) => number,
	mapWidth = 176,
	mapHeight = 112,
	padding = 8
): MinimapBounds {
	if (nodes.length === 0) {
		const worldW = 1000;
		const worldH = 700;
		const scale = Math.min((mapWidth - padding * 2) / worldW, (mapHeight - padding * 2) / worldH);
		return {
			minX: 0,
			minY: 0,
			width: worldW,
			height: worldH,
			scale,
			offsetX: (mapWidth - worldW * scale) / 2,
			offsetY: (mapHeight - worldH * scale) / 2
		};
	}

	let minX = Infinity;
	let minY = Infinity;
	let maxX = -Infinity;
	let maxY = -Infinity;

	for (const node of nodes) {
		const x = node.position.x;
		const y = node.position.y;
		const w = getWidth(node);
		const h = getHeight(node);
		if (x < minX) minX = x;
		if (y < minY) minY = y;
		if (x + w > maxX) maxX = x + w;
		if (y + h > maxY) maxY = y + h;
	}

	const worldW = Math.max(400, maxX - minX + 120);
	const worldH = Math.max(300, maxY - minY + 120);
	const scale = Math.min((mapWidth - padding * 2) / worldW, (mapHeight - padding * 2) / worldH);
	const offsetX = (mapWidth - worldW * scale) / 2;
	const offsetY = (mapHeight - worldH * scale) / 2;

	return {
		minX: minX - 60,
		minY: minY - 60,
		width: worldW,
		height: worldH,
		scale,
		offsetX,
		offsetY
	};
}

export function computeViewportRect(
	bounds: MinimapBounds,
	panX: number,
	panY: number,
	zoom: number,
	canvasWidth: number,
	canvasHeight: number
): MinimapViewportRect {
	const safeZoom = zoom > 0 ? zoom : 1;
	const viewGraphX = -panX / safeZoom;
	const viewGraphY = -panY / safeZoom;
	const viewGraphW = canvasWidth / safeZoom;
	const viewGraphH = canvasHeight / safeZoom;

	return {
		x: bounds.offsetX + (viewGraphX - bounds.minX) * bounds.scale,
		y: bounds.offsetY + (viewGraphY - bounds.minY) * bounds.scale,
		width: Math.max(8, viewGraphW * bounds.scale),
		height: Math.max(8, viewGraphH * bounds.scale)
	};
}

export function minimapPointToPan(
	bounds: MinimapBounds,
	localX: number,
	localY: number,
	zoom: number,
	canvasWidth: number,
	canvasHeight: number
): { panX: number; panY: number } {
	const safeScale = bounds.scale > 0 ? bounds.scale : 1;
	const graphX = bounds.minX + (localX - bounds.offsetX) / safeScale;
	const graphY = bounds.minY + (localY - bounds.offsetY) / safeScale;

	return {
		panX: Math.round(canvasWidth / 2 - graphX * zoom),
		panY: Math.round(canvasHeight / 2 - graphY * zoom)
	};
}
