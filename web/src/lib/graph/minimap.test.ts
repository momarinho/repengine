import test from 'node:test';
import assert from 'node:assert/strict';
import { computeMinimapBounds, computeViewportRect, minimapPointToPan } from './minimap.ts';
import type { GraphNode } from './types.ts';

test('computeMinimapBounds handles empty graph without NaN or Infinity', () => {
	const bounds = computeMinimapBounds([], () => 320, () => 120);
	assert.equal(Number.isFinite(bounds.scale), true);
	assert.ok(bounds.scale > 0);
	assert.equal(Number.isFinite(bounds.offsetX), true);
	assert.equal(Number.isFinite(bounds.offsetY), true);
});

test('minimapPointToPan and computeViewportRect round-trip centered on node', () => {
	const nodes: GraphNode[] = [
		{ id: 'n1', type: 'start', position: { x: 100, y: 100 }, data: {} },
		{ id: 'n2', type: 'exerciseBlock', position: { x: 600, y: 400 }, data: {} }
	];
	const bounds = computeMinimapBounds(nodes, () => 320, () => 120, 176, 112, 8);

	const targetGraphX = 760;
	const targetGraphY = 460;
	const localX = bounds.offsetX + (targetGraphX - bounds.minX) * bounds.scale;
	const localY = bounds.offsetY + (targetGraphY - bounds.minY) * bounds.scale;

	const { panX, panY } = minimapPointToPan(bounds, localX, localY, 1, 1000, 700);
	const rect = computeViewportRect(bounds, panX, panY, 1, 1000, 700);

	const rectCenterX = rect.x + rect.width / 2;
	const rectCenterY = rect.y + rect.height / 2;
	assert.ok(Math.abs(rectCenterX - localX) < 1);
	assert.ok(Math.abs(rectCenterY - localY) < 1);
});
