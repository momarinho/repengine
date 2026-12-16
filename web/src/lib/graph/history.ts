import { clonePlain } from './autoLayout.ts';
import type { WorkflowGraph } from './types.ts';

export interface HistoryEntry {
	label: string;
	graph: WorkflowGraph;
}

export interface HistoryStack {
	past: HistoryEntry[];
	future: HistoryEntry[];
	maxEntries: number;
}

export function createHistoryStack(maxEntries = 40): HistoryStack {
	return {
		past: [],
		future: [],
		maxEntries: Math.max(1, maxEntries)
	};
}

export function pushHistory(
	stack: HistoryStack,
	currentGraph: WorkflowGraph,
	label: string
): HistoryStack {
	const entry: HistoryEntry = {
		label,
		graph: clonePlain(currentGraph)
	};
	const nextPast = [...stack.past, entry];
	if (nextPast.length > stack.maxEntries) {
		nextPast.splice(0, nextPast.length - stack.maxEntries);
	}
	return {
		past: nextPast,
		future: [],
		maxEntries: stack.maxEntries
	};
}

export function undoHistory(
	stack: HistoryStack,
	currentGraph: WorkflowGraph
): { stack: HistoryStack; graph: WorkflowGraph; label: string } | null {
	if (stack.past.length === 0) return null;
	const target = stack.past[stack.past.length - 1];
	const nextPast = stack.past.slice(0, -1);
	const redoEntry: HistoryEntry = {
		label: target.label,
		graph: clonePlain(currentGraph)
	};
	return {
		stack: {
			past: nextPast,
			future: [redoEntry, ...stack.future].slice(0, stack.maxEntries),
			maxEntries: stack.maxEntries
		},
		graph: clonePlain(target.graph),
		label: target.label
	};
}

export function redoHistory(
	stack: HistoryStack,
	currentGraph: WorkflowGraph
): { stack: HistoryStack; graph: WorkflowGraph; label: string } | null {
	if (stack.future.length === 0) return null;
	const [target, ...restFuture] = stack.future;
	const undoEntry: HistoryEntry = {
		label: target.label,
		graph: clonePlain(currentGraph)
	};
	const nextPast = [...stack.past, undoEntry];
	if (nextPast.length > stack.maxEntries) {
		nextPast.splice(0, nextPast.length - stack.maxEntries);
	}
	return {
		stack: {
			past: nextPast,
			future: restFuture,
			maxEntries: stack.maxEntries
		},
		graph: clonePlain(target.graph),
		label: target.label
	};
}

export function canUndo(stack: HistoryStack): boolean {
	return stack.past.length > 0;
}

export function canRedo(stack: HistoryStack): boolean {
	return stack.future.length > 0;
}
