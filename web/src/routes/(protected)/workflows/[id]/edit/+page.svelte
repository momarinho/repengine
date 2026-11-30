<script lang="ts">
	import { browser } from '$app/environment';
	import { untrack } from 'svelte';
	import type { PageData } from './$types';
	import AddBlockModal from '$lib/editor/AddBlockModal.svelte';
	import BlockRenderer from '$lib/blocks/BlockRenderer.svelte';
	import AiArchitectModal from '$lib/components/AiArchitectModal.svelte';
	import RoutineJsonModal from '$lib/components/RoutineJsonModal.svelte';
	import { groupBlocksBySection, type SectionBlockGroup } from '$lib/sections/group';
	import type {
		DraftBlock,
		NodeType,
		SaveState,
		Workflow,
		WorkflowBlockApi,
		WorkflowVersion
	} from '$lib/editor/types';
	import {
		blockLabel,
		blockSnapshotSummary,
		defaultBlockForNodeType,
		resolveNodeTypeIcon,
		toDraftBlock,
		toWorkflowPayload
	} from '$lib/editor/types';

	const { data }: { data: PageData } = $props();

	const initialData = untrack(() => ({
		workflow: data.workflow ? JSON.parse(JSON.stringify(data.workflow)) : null,
		nodeTypes: data.nodeTypes ? JSON.parse(JSON.stringify(data.nodeTypes)) : [],
		versions: data.versions ? JSON.parse(JSON.stringify(data.versions)) : [],
		error: data.error
	})) as PageData;
	const workflow = initialData.workflow;
	const nodeTypes = initialData.nodeTypes;
	const initialVersions = initialData.versions;
	const initialError = initialData.error ?? '';
	const nodeTypeMap = new Map(nodeTypes.map((nodeType) => [nodeType.slug, nodeType]));

	let activeTab = $state<'editor' | 'preview' | 'history'>('editor');
	let showAddBlock = $state(false);
	let showAiModal = $state(false);
	let showJsonModal = $state(false);
	let jsonModalInitialTab = $state<'export' | 'import' | 'prompt'>('export');
	let addBlockInsertIndex = $state(0);
	let addBlockPlacementLabel = $state('');
	let title = $state('');
	let description = $state('');
	let isPublic = $state(false);
	let blocks = $state<DraftBlock[]>([]);
	let versions = $state<WorkflowVersion[]>([...initialVersions]);
	let selectedBlockId = $state<string | null>(null);
	let saveState = $state<SaveState>('idle');
	let statusMessage = $state(initialError);
	let updatedAt = $state('');
	let lastSavedFingerprint = $state('');
	let debounceHandle: ReturnType<typeof setTimeout> | null = null;
	let dragClientId = $state<string | null>(null);
	let dropClientId = $state<string | null>(null);
	let ignoreAutosave = $state(true);
	let saveInFlight = $state(false);
	let queuedSave = $state<{ source: 'autosave' | 'manual'; createVersion: boolean } | null>(null);
	let sectionCollapseState = $state<Record<string, boolean>>({});
	let sectionToDelete = $state<SectionBlockGroup<DraftBlock> | null>(null);
	let showAdvancedProgression = $state(false);
	let restoringVersionID = $state<number | null>(null);
	let undoStack = $state<Array<{
		title: string;
		description: string;
		isPublic: boolean;
		blocks: DraftBlock[];
		selectedBlockId: string | null;
	}>>([]);
	let redoStack = $state<Array<{
		title: string;
		description: string;
		isPublic: boolean;
		blocks: DraftBlock[];
		selectedBlockId: string | null;
	}>>([]);

	const hasWorkflow = $derived(Boolean(workflow));
	const selectedBlock = $derived(blocks.find((block) => block.client_id === selectedBlockId) ?? null);
	const hasUnsavedChanges = $derived(saveFingerprint() !== lastSavedFingerprint);
	const blockGroups = $derived(groupBlocksBySection(blocks));
	const waveWeeks = [1, 2, 3, 4, 5, 6] as const;

	function initializeFromWorkflow(next: Workflow): void {
		const previousSelectedIndex =
			selectedBlockId === null ? -1 : blocks.findIndex((block) => block.client_id === selectedBlockId);
		const shouldPreserveAddBlockContext = showAddBlock;
		const previousInsertIndex = addBlockInsertIndex;
		const previousPlacementLabel = addBlockPlacementLabel;
		const previousSelectedClientId = selectedBlockId;

		const nextBlocks = (next.blocks ?? []).map((block, index) => {
			const draft = toDraftBlock(block, index);
			const existing =
				(block.id !== undefined ? blocks.find((b) => b.id === block.id) : null) ??
				(blocks[index] && blocks[index].node_type_slug === block.node_type_slug ? blocks[index] : null);
			if (existing) {
				draft.client_id = existing.client_id;
			}
			return draft;
		});

		title = next.name;
		description = next.description;
		isPublic = next.is_public;
		blocks = nextBlocks;

		if (previousSelectedClientId && nextBlocks.some((b) => b.client_id === previousSelectedClientId)) {
			selectedBlockId = previousSelectedClientId;
		} else if (previousSelectedIndex >= 0 && previousSelectedIndex < nextBlocks.length) {
			selectedBlockId = nextBlocks[previousSelectedIndex]?.client_id ?? null;
		} else {
			selectedBlockId = nextBlocks[0]?.client_id ?? null;
		}

		addBlockInsertIndex = shouldPreserveAddBlockContext
			? Math.max(0, Math.min(previousInsertIndex, nextBlocks.length))
			: nextBlocks.length;
		addBlockPlacementLabel = shouldPreserveAddBlockContext ? previousPlacementLabel : '';
		updatedAt = next.updated_at;
		lastSavedFingerprint = saveFingerprint();
	}

	if (workflow) {
		initializeFromWorkflow(workflow);
		ignoreAutosave = false;
	}

	function saveFingerprint(): string {
		return JSON.stringify({
			name: title,
			description,
			is_public: isPublic,
			blocks: toWorkflowPayload(blocks)
		});
	}

	function selectBlock(clientId: string): void {
		if (selectedBlockId !== clientId) {
			showAdvancedProgression = false;
		}
		selectedBlockId = clientId;
	}

	function isSectionCollapsed(group: SectionBlockGroup<DraftBlock>): boolean {
		return sectionCollapseState[group.id] ?? group.collapsed;
	}

	function toggleSection(group: SectionBlockGroup<DraftBlock>): void {
		sectionCollapseState = {
			...sectionCollapseState,
			[group.id]: !isSectionCollapsed(group)
		};
	}

	function setBlockData(clientId: string, updater: (current: Record<string, unknown>) => Record<string, unknown>): void {
		blocks = blocks.map((block, index) =>
			block.client_id === clientId
				? { ...block, position: index, data: updater(JSON.parse(JSON.stringify(block.data))) }
				: { ...block, position: index }
		);
	}

	function updateBlockField(clientId: string, key: string, value: unknown): void {
		recordHistory();
		setBlockData(clientId, (current) => {
			if (value === '' || value === null || Number.isNaN(value)) {
				delete current[key];
				return current;
			}

			current[key] = value;
			return current;
		});
	}

	function updateBlockProgression(clientId: string, partial: Record<string, unknown>): void {
		recordHistory();
		setBlockData(clientId, (current) => {
			const currentProgression =
				current.progression && typeof current.progression === 'object'
					? (current.progression as Record<string, unknown>)
					: {};
			const updated = { ...currentProgression, ...partial };

			if (updated.type === 'none') {
				delete current.progression;
				delete current.increment;
				delete current.progression_rule;
			} else {
				current.progression = updated;
				if (updated.type === 'linear') {
					current.increment = typeof updated.increment === 'number' ? updated.increment : 2.5;
					current.progression_rule = (updated.rule as string) || 'add_each_session';
				}
			}
			return current;
		});
	}

	function handleJsonApply(result: {
		name: string;
		description: string;
		blocks: DraftBlock[];
		action: 'replace' | 'append';
	}): void {
		recordHistory();
		if (result.action === 'replace') {
			title = result.name;
			description = result.description;
			blocks = result.blocks;
			selectedBlockId = blocks[0]?.client_id ?? null;
		} else {
			blocks = [...blocks, ...result.blocks];
		}
		saveState = 'dirty';
		statusMessage = 'Unsaved changes (JSON imported)';
	}

	function normalizeInsertIndex(index: number): number {
		return Math.max(0, Math.min(index, blocks.length));
	}

	function closeAddBlockModal(): void {
		showAddBlock = false;
		addBlockInsertIndex = blocks.length;
		addBlockPlacementLabel = '';
	}

	function blockInsertLabel(block: DraftBlock): string {
		if (block.node_type_slug === 'section') {
			const title =
				typeof block.data.title === 'string' && block.data.title.trim() !== ''
					? block.data.title.trim()
					: typeof block.data.label === 'string' && block.data.label.trim() !== ''
						? block.data.label.trim()
						: '';
			return title || 'this section';
		}

		if (typeof block.data.exercise_name === 'string' && block.data.exercise_name.trim() !== '') {
			return block.data.exercise_name.trim();
		}

		return nodeTypeMap.get(block.node_type_slug)?.name ?? blockLabel(block.node_type_slug);
	}

	function openAddBlockModal(index: number, placementLabel: string): void {
		addBlockInsertIndex = normalizeInsertIndex(index);
		addBlockPlacementLabel = placementLabel;
		showAddBlock = true;
	}

	function openAddAtStart(): void {
		openAddBlockModal(0, 'Insert at the start of this routine');
	}

	function openAddAfterBlock(clientId: string): void {
		const index = blocks.findIndex((block) => block.client_id === clientId);
		if (index < 0) {
			openAddBlockModal(blocks.length, 'Insert at the end of this routine');
			return;
		}

		openAddBlockModal(index + 1, `Insert after ${blockInsertLabel(blocks[index])}`);
	}

	function openAddFromToolbar(): void {
		if (!selectedBlockId) {
			openAddBlockModal(blocks.length, 'Insert at the end of this routine');
			return;
		}

		openAddAfterBlock(selectedBlockId);
	}

	function addBlock(nodeType: NodeType): void {
		recordHistory();
		const insertIndex = normalizeInsertIndex(addBlockInsertIndex);
		const newBlock = defaultBlockForNodeType(nodeType, insertIndex);
		const nextBlocks = [...blocks];
		nextBlocks.splice(insertIndex, 0, newBlock);
		blocks = nextBlocks.map((block, index) => ({ ...block, position: index }));
		selectedBlockId = newBlock.client_id;
		closeAddBlockModal();
	}

	function handleAiApply(generated: {
		name: string;
		description: string;
		blocks: WorkflowBlockApi[];
		action: 'replace' | 'append';
	}): void {
		recordHistory();
		const incomingDraftBlocks = (generated.blocks ?? []).map((b, i) => toDraftBlock(b, i));

		if (generated.action === 'replace') {
			if (generated.name && generated.name.trim()) {
				title = generated.name.trim();
			}
			if (generated.description && generated.description.trim()) {
				description = generated.description.trim();
			}
			blocks = incomingDraftBlocks.map((b, idx) => ({ ...b, position: idx }));
			selectedBlockId = incomingDraftBlocks[0]?.client_id ?? null;
		} else {
			const startingPos = blocks.length;
			const reindexed = incomingDraftBlocks.map((b, idx) => ({
				...b,
				position: startingPos + idx
			}));
			blocks = [...blocks, ...reindexed];
			selectedBlockId = reindexed[0]?.client_id ?? selectedBlockId;
		}
	}

	function promptDeleteSection(group: SectionBlockGroup<DraftBlock>): void {
		if (!group.section) return;
		sectionToDelete = group;
	}

	function deleteSectionGroup(group: SectionBlockGroup<DraftBlock>, deleteBlocks = true): void {
		recordHistory();
		const idsToRemove = new Set<string>();
		if (group.section) {
			idsToRemove.add(group.section.client_id);
		}
		if (deleteBlocks) {
			for (const block of group.blocks) {
				idsToRemove.add(block.client_id);
			}
		}

		const nextBlocks = blocks.filter((block) => !idsToRemove.has(block.client_id));
		blocks = nextBlocks.map((block, index) => ({ ...block, position: index }));

		if (selectedBlockId && idsToRemove.has(selectedBlockId)) {
			selectedBlockId = blocks[0]?.client_id ?? null;
		}

		if (group.id in sectionCollapseState) {
			const nextCollapse = { ...sectionCollapseState };
			delete nextCollapse[group.id];
			sectionCollapseState = nextCollapse;
		}

		const count = group.blocks.length;
		const label = group.kind === 'day' ? 'Day' : 'Section';
		sectionToDelete = null;
		statusMessage = deleteBlocks
			? `Deleted ${label} "${group.title}" and ${count} block(s)`
			: `Removed header for ${label} "${group.title}"`;
	}

	function removeSelectedBlock(): void {
		if (!selectedBlockId) return;

		const targetBlock = blocks.find((block) => block.client_id === selectedBlockId);
		if (targetBlock?.node_type_slug === 'section') {
			const group = blockGroups.find((g) => g.section?.client_id === selectedBlockId);
			if (group) {
				promptDeleteSection(group);
				return;
			}
		}

		recordHistory();
		const nextBlocks = blocks.filter((block) => block.client_id !== selectedBlockId);
		blocks = nextBlocks.map((block, index) => ({ ...block, position: index }));
		selectedBlockId = blocks[0]?.client_id ?? null;
	}

	function resolveLinearRule(blockData: Record<string, unknown>): string {
		if (typeof blockData.progression_rule === 'string' && blockData.progression_rule.trim()) {
			const rule = blockData.progression_rule.trim();
			if (rule === 'gzclp_hypertrophy_t1' || rule === 'gzclp_hypertrophy_t2' || rule === 'gzclp_hypertrophy_t3' || rule === 'custom') {
				return 'gzclp_custom';
			}
			return rule;
		}
		const failSeq = typeof blockData.fail_sequence === 'string' ? blockData.fail_sequence.trim() : '';
		if (failSeq === '3x5+ -> 5x3+ -> 6x2+') return 'gzclp_standard_t1';
		if (failSeq === '3x10 -> 3x8 -> 3x6') return 'gzclp_standard_t2';
		if (blockData.min_amrap_reps === 25) return 'gzclp_standard_t3';
		if (typeof blockData.min_reps === 'number' && typeof blockData.max_reps === 'number') return 'double_progression';
		if (failSeq !== '' || blockData.min_amrap_reps !== undefined) return 'gzclp_custom';
		return 'gzclp_standard_t1';
	}

	function handleLinearRuleChange(clientId: string, newRule: string): void {
		recordHistory();
		setBlockData(clientId, (current) => {
			current.progression_rule = newRule;
			delete current.bounce_to_base;

			if (newRule === 'gzclp_standard_t1') {
				current.fail_sequence = '3x5+ -> 5x3+ -> 6x2+';
				if (typeof current.reset_percent !== 'number') current.reset_percent = 0.85;
				if (typeof current.sets !== 'number') current.sets = 3;
				if (typeof current.reps !== 'string' || current.reps === '10' || current.reps === '15+') current.reps = '5+';
				if (typeof current.rest_seconds !== 'number' || current.rest_seconds < 180) current.rest_seconds = 180;
			} else if (newRule === 'gzclp_standard_t2') {
				current.fail_sequence = '3x10 -> 3x8 -> 3x6';
				if (typeof current.reset_percent !== 'number') current.reset_percent = 0.85;
				if (typeof current.sets !== 'number') current.sets = 3;
				if (typeof current.reps !== 'string' || current.reps === '5' || current.reps === '5+' || current.reps === '3+' || current.reps === '15+') current.reps = '10';
				if (typeof current.rest_seconds !== 'number') current.rest_seconds = 120;
			} else if (newRule === 'gzclp_standard_t3') {
				current.min_amrap_reps = 25;
				delete current.fail_sequence;
				if (typeof current.sets !== 'number') current.sets = 3;
				if (typeof current.reps !== 'string' || current.reps === '5' || current.reps === '10') current.reps = '15+';
				if (typeof current.rest_seconds !== 'number') current.rest_seconds = 60;
			} else if (newRule === 'gzclp_custom') {
				if (!current.fail_sequence && !current.min_amrap_reps) {
					current.fail_sequence = '5x3+ -> 6x2+';
				}
				if (typeof current.reset_percent !== 'number') current.reset_percent = 0.85;
				showAdvancedProgression = true;
			} else if (newRule === 'double_progression') {
				if (typeof current.min_reps !== 'number') current.min_reps = 8;
				if (typeof current.max_reps !== 'number') current.max_reps = 12;
				if (typeof current.sets !== 'number') current.sets = 3;
				if (typeof current.reps !== 'string' || current.reps === '5' || current.reps === '3+' || current.reps === '5+') current.reps = '8-12';
				delete current.fail_sequence;
			} else if (newRule === 'add_each_session' || newRule === 'add_weekly') {
				delete current.fail_sequence;
				if (typeof current.reset_percent !== 'number') current.reset_percent = 0.9;
			}
			return current;
		});
	}

	function moveBlock(clientId: string, direction: -1 | 1): void {
		const index = blocks.findIndex((block) => block.client_id === clientId);
		const nextIndex = index + direction;
		if (index < 0 || nextIndex < 0 || nextIndex >= blocks.length) return;

		recordHistory();
		const next = [...blocks];
		const [moved] = next.splice(index, 1);
		next.splice(nextIndex, 0, moved);
		blocks = next.map((block, position) => ({ ...block, position }));
	}

	function handleDragStart(clientId: string): void {
		dragClientId = clientId;
	}

	function handleDrop(targetClientId: string): void {
		if (!dragClientId || dragClientId === targetClientId) {
			dragClientId = null;
			dropClientId = null;
			return;
		}

		const from = blocks.findIndex((block) => block.client_id === dragClientId);
		const to = blocks.findIndex((block) => block.client_id === targetClientId);
		if (from < 0 || to < 0) {
			dragClientId = null;
			dropClientId = null;
			return;
		}

		recordHistory();
		const next = [...blocks];
		const [moved] = next.splice(from, 1);
		next.splice(to, 0, moved);
		blocks = next.map((block, position) => ({ ...block, position }));
		dragClientId = null;
		dropClientId = null;
	}

	async function reloadFromServer(message: string): Promise<void> {
		if (!workflow) return;

		const [workflowResponse, versionsResponse] = await Promise.all([
			fetch(`/api/workflows/${workflow.id}`),
			fetch(`/api/workflows/${workflow.id}/versions`)
		]);
		const workflowBody = await workflowResponse.json().catch(() => null);
		const versionsBody = await versionsResponse.json().catch(() => null);

		if (workflowResponse.ok && workflowBody) {
			initializeFromWorkflow(workflowBody as Workflow);
		}

		if (versionsResponse.ok && versionsBody && Array.isArray(versionsBody.data)) {
			versions = versionsBody.data as WorkflowVersion[];
		}

		saveState = 'conflict';
		statusMessage = message;
	}

	async function runPersist(source: 'autosave' | 'manual', createVersion = false): Promise<void> {
		if (!workflow) return;

		saveState = 'saving';
		statusMessage = source === 'manual' ? 'Saving routine...' : 'Autosaving changes...';

		const payload = {
			name: title.trim() || 'Untitled Routine',
			description,
			is_public: isPublic,
			updated_at: updatedAt,
			blocks: toWorkflowPayload(blocks)
		};

		const response = await fetch(`/api/workflows/${workflow.id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(payload)
		});

		const body = await response.json().catch(() => null);

		if (response.status === 409) {
			await reloadFromServer('Conflict detected. Latest saved state has been reloaded.');
			return;
		}

		if (!response.ok || !body) {
			saveState = 'error';
			statusMessage = body?.message ?? 'Unable to save routine.';
			return;
		}

		initializeFromWorkflow(body as Workflow);
		saveState = 'saved';
		statusMessage = source === 'manual' ? 'Routine saved.' : 'Saved';

		if (createVersion) {
			const versionResponse = await fetch(`/api/workflows/${workflow.id}/versions`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					commit_message: `Saved ${new Date().toLocaleString()}`,
					snapshot: {
						name: title,
						description,
						is_public: isPublic,
						blocks: toWorkflowPayload(blocks)
					}
				})
			});

			const versionBody = await versionResponse.json().catch(() => null);
			if (versionResponse.ok && versionBody) {
				versions = [versionBody as WorkflowVersion, ...versions];
			}
		}
	}

	async function persist(source: 'autosave' | 'manual', createVersion = false): Promise<void> {
		if (debounceHandle) {
			clearTimeout(debounceHandle);
			debounceHandle = null;
		}

		if (saveInFlight) {
			queuedSave = { source, createVersion: queuedSave?.createVersion || createVersion };
			return;
		}

		saveInFlight = true;

		try {
			await runPersist(source, createVersion);
		} finally {
			saveInFlight = false;

			if (queuedSave) {
				const next = queuedSave;
				queuedSave = null;
				await persist(next.source, next.createVersion);
			}
		}
	}

	async function restoreVersion(version: WorkflowVersion): Promise<void> {
		if (!workflow) return;
		if (restoringVersionID !== null) return;
		if (!confirm(`Restore version ${version.version_number}? This will overwrite the current routine draft.`)) {
			return;
		}

		restoringVersionID = version.id;
		statusMessage = '';

		const response = await fetch(`/api/workflows/${workflow.id}/versions/${version.id}/restore`, {
			method: 'POST'
		});
		const body = await response.json().catch(() => null);

		if (!response.ok || !body) {
			statusMessage = body?.message ?? 'Unable to restore version.';
			restoringVersionID = null;
			return;
		}

		initializeFromWorkflow(body as Workflow);
		saveState = 'saved';
		statusMessage = `Version ${version.version_number} restored.`;
		restoringVersionID = null;
	}

	function captureState() {
		return {
			title,
			description,
			isPublic,
			blocks: JSON.parse(JSON.stringify(blocks)),
			selectedBlockId
		};
	}

	function recordHistory() {
		const currentState = captureState();
		if (undoStack.length > 0) {
			const last = undoStack[undoStack.length - 1];
			if (
				last.title === currentState.title &&
				last.description === currentState.description &&
				last.isPublic === currentState.isPublic &&
				JSON.stringify(last.blocks) === JSON.stringify(currentState.blocks)
			) {
				return;
			}
		}
		undoStack = [...undoStack, currentState];
		if (undoStack.length > 30) {
			undoStack = undoStack.slice(1);
		}
		redoStack = [];
	}

	function undo() {
		if (undoStack.length === 0) return;
		const currentState = captureState();
		redoStack = [...redoStack, currentState];

		const previousState = undoStack[undoStack.length - 1];
		undoStack = undoStack.slice(0, -1);

		title = previousState.title;
		description = previousState.description;
		isPublic = previousState.isPublic;
		blocks = previousState.blocks;
		selectedBlockId = previousState.selectedBlockId;
	}

	function redo() {
		if (redoStack.length === 0) return;
		const currentState = captureState();
		undoStack = [...undoStack, currentState];

		const nextState = redoStack[redoStack.length - 1];
		redoStack = redoStack.slice(0, -1);

		title = nextState.title;
		description = nextState.description;
		isPublic = nextState.isPublic;
		blocks = nextState.blocks;
		selectedBlockId = nextState.selectedBlockId;
	}

	function handleKeyDown(event: KeyboardEvent) {
		const isMod = event.ctrlKey || event.metaKey;
		if (isMod && !event.altKey) {
			if (event.key.toLowerCase() === 'z') {
				event.preventDefault();
				if (event.shiftKey) {
					redo();
				} else {
					undo();
				}
			} else if (event.key.toLowerCase() === 'y') {
				event.preventDefault();
				redo();
			}
		}
	}

	$effect(() => {
		if (ignoreAutosave || !workflow) {
			return;
		}

		const fingerprint = saveFingerprint();
		if (fingerprint === lastSavedFingerprint) {
			if (saveState === 'dirty') {
				saveState = 'idle';
				statusMessage = '';
			}
			return;
		}

		if (debounceHandle) {
			clearTimeout(debounceHandle);
		}

		saveState = 'dirty';
		statusMessage = 'Unsaved changes';

		debounceHandle = setTimeout(() => {
			void persist('autosave');
		}, 1500);

		return () => {
			if (debounceHandle) {
				clearTimeout(debounceHandle);
				debounceHandle = null;
			}
		};
	});

	$effect(() => {
		if (!browser || !hasUnsavedChanges) {
			return;
		}

		const handleBeforeUnload = (event: BeforeUnloadEvent) => {
			event.preventDefault();
			event.returnValue = '';
		};

		window.addEventListener('beforeunload', handleBeforeUnload);

		return () => {
			window.removeEventListener('beforeunload', handleBeforeUnload);
		};
	});

	function statusTone(state: SaveState): string {
		switch (state) {
			case 'saved':
				return 'text-tertiary';
			case 'dirty':
				return 'text-secondary';
			case 'saving':
				return 'text-primary';
			case 'conflict':
				return 'text-secondary';
			case 'error':
				return 'text-error';
			default:
				return 'text-on-surface-variant';
		}
	}
</script>

<svelte:head>
	<title>{workflow ? `${workflow.name} - Block Editor` : 'Block Editor'}</title>
</svelte:head>

<svelte:window onkeydown={handleKeyDown} />

{#if !hasWorkflow}
	<div class="min-h-screen bg-background px-6 py-10">
		<div class="mx-auto max-w-5xl">
			<div class="rounded-lg border border-outline-variant/25 bg-surface-container p-8">
				<h1 class="font-headline text-2xl font-semibold text-on-surface">Routine unavailable</h1>
				<p class="mt-3 text-sm text-on-surface-variant">{data.error ?? 'The editor could not load this routine.'}</p>
				<a
					href="/dashboard"
					class="mt-6 inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-semibold text-on-primary-fixed transition-opacity hover:opacity-90"
				>
					<span class="material-symbols-outlined text-base">arrow_back</span>
					Back to dashboard
				</a>
			</div>
		</div>
	</div>
{:else}
	<div class="min-h-screen bg-background text-on-surface">
		<header class="sticky top-0 z-30 border-b border-outline-variant/15 bg-background/92 backdrop-blur">
			<div class="mx-auto flex flex-col md:flex-row md:items-center justify-between gap-3 sm:gap-4 px-4 sm:px-6 py-3 sm:py-4 max-w-[1600px]">
				<div class="min-w-0 flex-1">
					<div class="flex items-center gap-2.5 sm:gap-3">
						<a href="/dashboard" class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-surface-container text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface">
							<span class="material-symbols-outlined">arrow_back</span>
						</a>
						<div class="min-w-0 flex-1">
							<input
								class="w-full min-w-0 border-0 bg-transparent px-0 text-xl sm:text-2xl font-semibold text-on-surface outline-none"
								bind:value={title}
								placeholder="Untitled Routine"
								onfocus={() => recordHistory()}
							/>
							<input
								class="mt-0.5 w-full min-w-0 border-0 bg-transparent px-0 text-xs sm:text-sm text-on-surface-variant outline-none"
								bind:value={description}
								placeholder="Add a routine description"
								onfocus={() => recordHistory()}
							/>
						</div>
					</div>
				</div>

				<div class="flex flex-wrap items-center gap-2 sm:gap-3">
					<a
						href={`/workflows/${workflow!.id}/studio`}
						class="inline-flex h-10 sm:h-11 items-center gap-1.5 rounded-xl border border-indigo-500/30 bg-indigo-950/40 px-3 sm:px-3.5 text-xs sm:text-sm font-semibold text-indigo-300 transition-colors hover:bg-indigo-900/50 hover:text-indigo-200 shadow-sm"
						title="Open Visual Node Graph Studio"
					>
						<span class="material-symbols-outlined text-base">hub</span>
						<span class="hidden sm:inline">Graph Studio</span>
					</a>
					<a
						href={`/workflows/${workflow!.id}/play`}
						class="btn-primary-gradient inline-flex h-10 sm:h-11 items-center gap-1.5 sm:gap-2 rounded-xl px-3.5 sm:px-4 text-xs sm:text-sm font-bold text-on-primary-fixed shadow-md hover:brightness-110 active:scale-95 transition-all"
					>
						<span class="material-symbols-outlined text-base sm:text-lg">play_circle</span>
						Play
					</a>
					<button
						type="button"
						onclick={() => { jsonModalInitialTab = 'export'; showJsonModal = true; }}
						class="inline-flex h-10 sm:h-11 items-center gap-1.5 rounded-xl border border-outline-variant/20 bg-surface-container-low px-3 sm:px-3.5 text-xs sm:text-sm font-semibold text-on-surface transition-colors hover:bg-surface-container"
						title="Export or Import Routine as JSON"
					>
						<span class="material-symbols-outlined text-base">data_object</span>
						<span class="hidden sm:inline">JSON</span>
					</button>
					<div class="inline-flex h-10 sm:h-11 items-center rounded-xl border border-outline-variant/20 bg-surface-container-low p-1">
						<button
							type="button"
							class="flex h-8 w-8 sm:h-9 sm:w-9 items-center justify-center rounded-lg text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface disabled:opacity-40"
							onclick={undo}
							disabled={undoStack.length === 0}
							title="Undo (Ctrl+Z)"
						>
							<span class="material-symbols-outlined text-[18px] sm:text-[20px]">undo</span>
						</button>
						<button
							type="button"
							class="flex h-8 w-8 sm:h-9 sm:w-9 items-center justify-center rounded-lg text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface disabled:opacity-40"
							onclick={redo}
							disabled={redoStack.length === 0}
							title="Redo (Ctrl+Y)"
						>
							<span class="material-symbols-outlined text-[18px] sm:text-[20px]">redo</span>
						</button>
					</div>
					<div class={`rounded-xl border border-outline-variant/20 px-2.5 sm:px-3 py-1.5 sm:py-2 text-[10px] sm:text-xs font-semibold uppercase tracking-[0.16em] ${statusTone(saveState)}`}>
						{saveState === 'idle' ? 'Ready' : saveState}
					</div>
					<button
						type="button"
						class="inline-flex h-10 sm:h-11 items-center gap-1.5 sm:gap-2 rounded-xl bg-primary px-3 sm:px-4 text-xs sm:text-sm font-bold text-on-primary-fixed transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-60"
						onclick={() => persist('manual', true)}
						disabled={saveInFlight}
					>
						<span class="material-symbols-outlined text-base">save</span>
						<span>Save</span>
					</button>
				</div>
			</div>

			<div class="mx-auto flex flex-wrap items-center justify-between gap-3 px-4 sm:px-6 pb-3 sm:pb-4 max-w-[1600px]">
				<div class="inline-flex w-full sm:w-auto rounded-xl border border-outline-variant/20 bg-surface-container-low p-1">
					{#each ['editor', 'preview', 'history'] as tab}
						<button
							type="button"
							class={`flex-1 sm:flex-initial rounded-lg px-3.5 sm:px-4 py-1.5 sm:py-2 text-xs sm:text-sm font-semibold capitalize transition-colors text-center ${
								activeTab === tab
									? 'bg-surface-container-high text-on-surface shadow-sm'
									: 'text-on-surface-variant hover:text-on-surface'
							}`}
							onclick={() => (activeTab = tab as typeof activeTab)}
						>
							{tab}
						</button>
					{/each}
				</div>

				<label class="flex items-center gap-2 rounded-xl border border-outline-variant/20 bg-surface-container-low px-3 py-1.5 text-xs text-on-surface-variant cursor-pointer">
					<input type="checkbox" bind:checked={isPublic} class="rounded border-outline-variant/50 bg-surface-container-high" />
					<span>Public routine</span>
				</label>
			</div>
		</header>

		<!-- Mobile Editor Awareness Advisory Banner -->
		<div class="block md:hidden border-b border-primary/20 bg-primary/10 px-4 py-3 text-xs text-on-surface">
			<div class="flex items-center justify-between gap-3">
				<div class="flex items-center gap-2 min-w-0">
					<span class="material-symbols-outlined text-base text-primary shrink-0">info</span>
					<p class="text-xs text-on-surface-variant leading-snug">
						The block canvas is optimized for larger screens. You can edit here, or jump straight to the Workout Player.
					</p>
				</div>
				<a
					href={`/workflows/${workflow!.id}/play`}
					class="shrink-0 rounded-md bg-primary px-3 py-1.5 text-xs font-bold text-on-primary-fixed shadow-sm hover:brightness-110"
				>
					Play
				</a>
			</div>
		</div>

		<div class="mx-auto grid max-w-[1600px] gap-6 px-6 py-6 xl:grid-cols-[minmax(0,1fr)_380px]">
			<section class="space-y-4">
				{#if statusMessage}
						<div class={`rounded-md border px-4 py-3 text-sm ${
							saveState === 'error'
								? 'border-error/40 bg-error/10 text-error'
							: saveState === 'conflict'
								? 'border-secondary/30 bg-secondary/10 text-secondary'
								: saveState === 'dirty'
									? 'border-outline-variant/25 bg-surface-container text-on-surface'
								: 'border-outline-variant/20 bg-surface-container-low text-on-surface-variant'
						}`}>
						<div class="flex items-center justify-between gap-4">
							<p>{statusMessage}</p>

							{#if saveState === 'error' || saveState === 'conflict'}
								<button
									type="button"
									class="rounded-md border border-current/25 px-3 py-1.5 text-xs font-semibold uppercase tracking-[0.16em]"
									onclick={() => reloadFromServer('Latest saved state reloaded.')}
								>
									Reload
								</button>
							{/if}
						</div>
					</div>
				{/if}

				{#if activeTab === 'editor'}
					<div class="flex items-center justify-between rounded-md border border-outline-variant/20 bg-surface-container-low px-4 py-3">
						<div>
							<p class="text-sm font-semibold text-on-surface">Canvas</p>
							<p class="text-xs text-on-surface-variant">Drag to reorder. Changes auto-save after 1.5s.</p>
						</div>
						<div class="flex items-center gap-2">
							<button
								type="button"
								class="inline-flex items-center gap-2 rounded-md border border-outline-variant/25 bg-surface-container px-3 py-2 text-sm font-semibold text-on-surface transition-colors hover:bg-surface-container-high"
								onclick={() => { jsonModalInitialTab = 'import'; showJsonModal = true; }}
								title="Import JSON into this routine"
							>
								<span class="material-symbols-outlined text-base">file_upload</span>
								Import JSON
							</button>
							<button
								type="button"
								class="inline-flex items-center gap-2 rounded-md border border-primary/40 bg-primary/10 px-3 py-2 text-sm font-semibold text-primary transition-colors hover:bg-primary/20"
								onclick={() => (showAiModal = true)}
							>
								<span class="material-symbols-outlined text-base">auto_awesome</span>
								AI Architect
							</button>
							<button
								type="button"
								class="inline-flex items-center gap-2 rounded-md border border-outline-variant/20 bg-surface-container px-3 py-2 text-sm font-semibold text-on-surface transition-colors hover:bg-surface-container-high"
								onclick={openAddFromToolbar}
							>
								<span class="material-symbols-outlined text-base">add</span>
								{selectedBlock ? 'Add After Selected' : 'Add Block'}
							</button>
						</div>
					</div>

					{#if blocks.length === 0}
						<div class="rounded-md border border-dashed border-outline-variant/30 bg-surface-container-low px-8 py-16 text-center">
							<p class="text-base font-semibold text-on-surface">No blocks yet</p>
							<p class="mt-2 text-sm text-on-surface-variant">Start the routine with a section, exercise, timed effort, repeat, wave, or rest block.</p>
							<div class="mt-6 flex flex-wrap justify-center items-center gap-3">
								<button
									type="button"
									class="inline-flex items-center gap-2 rounded-md border border-outline-variant/25 bg-surface-container px-4 py-2 text-sm font-semibold text-on-surface transition-colors hover:bg-surface-container-high"
									onclick={() => { jsonModalInitialTab = 'import'; showJsonModal = true; }}
								>
									<span class="material-symbols-outlined text-base">file_upload</span>
									Import from JSON
								</button>
								<button
									type="button"
									class="inline-flex items-center gap-2 rounded-md border border-primary/40 bg-primary/10 px-4 py-2 text-sm font-semibold text-primary transition-colors hover:bg-primary/20"
									onclick={() => (showAiModal = true)}
								>
									<span class="material-symbols-outlined text-base">auto_awesome</span>
									Generate with AI Architect
								</button>
								<button
									type="button"
									class="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-semibold text-on-primary-fixed transition-opacity hover:opacity-90"
									onclick={openAddAtStart}
								>
									<span class="material-symbols-outlined text-base">add</span>
									Add first block
								</button>
							</div>
						</div>
					{:else}
						<div class="space-y-4">
							<button
								type="button"
								class="flex w-full items-center justify-center gap-2 rounded-md border border-dashed border-outline-variant/30 bg-surface-container-low px-4 py-3 text-sm font-semibold text-on-surface-variant transition-colors hover:border-primary/40 hover:bg-surface-container hover:text-on-surface"
								onclick={openAddAtStart}
							>
								<span class="material-symbols-outlined text-base">add</span>
								Add block at the start
							</button>

							{#each blockGroups as group (group.id)}
								<div class="rounded-md border border-outline-variant/20 bg-surface-container-low p-3">
									{#if group.section}
										{@const block = group.section}
										{@const index = blocks.findIndex((candidate) => candidate.client_id === block.client_id)}
										<div
											role="listitem"
											class={`rounded-md border bg-surface-container p-4 transition-colors ${
												selectedBlockId === block.client_id
													? 'border-primary/50 ring-1 ring-primary/30'
													: dropClientId === block.client_id
														? 'border-secondary/50'
														: 'border-outline-variant/20'
											}`}
											draggable="true"
											ondragstart={() => handleDragStart(block.client_id)}
											ondragover={(event) => {
												event.preventDefault();
												dropClientId = block.client_id;
											}}
											ondragleave={() => {
												if (dropClientId === block.client_id) dropClientId = null;
											}}
											ondrop={() => handleDrop(block.client_id)}
											ondragend={() => {
												dragClientId = null;
												dropClientId = null;
											}}
										>
											<div class="flex items-start gap-4">
												<div class="flex flex-col items-center gap-2 pt-1">
													<button
														type="button"
														class="flex h-8 w-8 items-center justify-center rounded-md text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
														onclick={() => moveBlock(block.client_id, -1)}
													>
														<span class="material-symbols-outlined text-base">keyboard_arrow_up</span>
													</button>
													<span class="material-symbols-outlined cursor-grab text-on-surface-variant">drag_indicator</span>
													<button
														type="button"
														class="flex h-8 w-8 items-center justify-center rounded-md text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
														onclick={() => moveBlock(block.client_id, 1)}
													>
														<span class="material-symbols-outlined text-base">keyboard_arrow_down</span>
													</button>
												</div>

												<div
													role="button"
													tabindex="0"
													class="min-w-0 flex-1 cursor-pointer text-left"
													onclick={() => selectBlock(block.client_id)}
													onkeydown={(event) => {
														if (event.key === 'Enter' || event.key === ' ') {
															event.preventDefault();
															selectBlock(block.client_id);
														}
													}}
												>
													<div class="mb-3 flex items-center justify-between gap-4">
														<div class="flex items-center gap-3">
															<div class="flex h-10 w-10 items-center justify-center rounded-md bg-surface-container-high text-primary">
																<span class="material-symbols-outlined">
																	{resolveNodeTypeIcon(nodeTypeMap.get(block.node_type_slug)?.icon ?? 'extension')}
																</span>
															</div>
															<div>
																<p class="text-sm font-semibold text-on-surface">{group.title}</p>
																<p class="text-xs text-on-surface-variant">
																	{group.subtitle || nodeTypeMap.get(block.node_type_slug)?.description || 'Routine section'}
																</p>
															</div>
														</div>
														<div class="flex items-center gap-2">
															<span class="rounded bg-surface-container-high px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.18em] text-on-surface-variant">
																#{index + 1}
															</span>
															<button
																type="button"
																class="inline-flex items-center gap-1 rounded-md border border-outline-variant/20 px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.16em] text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
																onclick={(event) => {
																	event.stopPropagation();
																	openAddAfterBlock(block.client_id);
																}}
															>
																<span class="material-symbols-outlined text-sm">add</span>
																Below
															</button>
															<button
																type="button"
																class="inline-flex items-center gap-1 rounded-md border border-error/30 px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.16em] text-error transition-colors hover:bg-error-container/30 hover:border-error/50 cursor-pointer"
																title={`Delete ${group.kind === 'day' ? 'Day' : 'Section'}`}
																onclick={(event) => {
																	event.stopPropagation();
																	promptDeleteSection(group);
																}}
															>
																<span class="material-symbols-outlined text-sm">delete</span>
																Delete
															</button>
														</div>
													</div>
													<BlockRenderer block={block} nodeType={nodeTypeMap.get(block.node_type_slug)} />
												</div>

												<button
													type="button"
													class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
													aria-label={isSectionCollapsed(group) ? 'Expand section' : 'Collapse section'}
													onclick={() => toggleSection(group)}
												>
													<span class="material-symbols-outlined">{isSectionCollapsed(group) ? 'unfold_more' : 'unfold_less'}</span>
												</button>
											</div>
										</div>
									{:else}
										<div class="flex items-center justify-between px-2 py-2">
											<div>
												<p class="text-sm font-semibold text-on-surface">{group.title}</p>
												<p class="text-xs text-on-surface-variant">{group.subtitle}</p>
											</div>
											<span class="rounded bg-surface-container-high px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.18em] text-on-surface-variant">{group.blocks.length} blocks</span>
										</div>
									{/if}

									{#if !isSectionCollapsed(group)}
										<ul class="mt-3 space-y-3 border-l border-outline-variant/30 pl-4">
											{#each group.blocks as block (block.client_id)}
												{@const index = blocks.findIndex((candidate) => candidate.client_id === block.client_id)}
												<li
													class={`rounded-md border bg-surface-container p-4 transition-colors ${
														selectedBlockId === block.client_id
															? 'border-primary/50 ring-1 ring-primary/30'
															: dropClientId === block.client_id
																? 'border-secondary/50'
																: 'border-outline-variant/20'
													}`}
													draggable="true"
													ondragstart={() => handleDragStart(block.client_id)}
													ondragover={(event) => {
														event.preventDefault();
														dropClientId = block.client_id;
													}}
													ondragleave={() => {
														if (dropClientId === block.client_id) dropClientId = null;
													}}
													ondrop={() => handleDrop(block.client_id)}
													ondragend={() => {
														dragClientId = null;
														dropClientId = null;
													}}
												>
													<div class="flex items-start gap-4">
														<div class="flex flex-col items-center gap-2 pt-1">
															<button
																type="button"
																class="flex h-8 w-8 items-center justify-center rounded-md text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
																onclick={() => moveBlock(block.client_id, -1)}
															>
																<span class="material-symbols-outlined text-base">keyboard_arrow_up</span>
															</button>
															<span class="material-symbols-outlined cursor-grab text-on-surface-variant">drag_indicator</span>
															<button
																type="button"
																class="flex h-8 w-8 items-center justify-center rounded-md text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
																onclick={() => moveBlock(block.client_id, 1)}
															>
																<span class="material-symbols-outlined text-base">keyboard_arrow_down</span>
															</button>
														</div>

														<div
															role="button"
															tabindex="0"
															class="min-w-0 flex-1 cursor-pointer text-left"
															onclick={() => selectBlock(block.client_id)}
															onkeydown={(event) => {
																if (event.key === 'Enter' || event.key === ' ') {
																	event.preventDefault();
																	selectBlock(block.client_id);
																}
															}}
														>
															<div class="mb-3 flex items-center justify-between gap-4">
																<div class="flex items-center gap-3">
																	<div class="flex h-10 w-10 items-center justify-center rounded-md bg-surface-container-high text-primary">
																		<span class="material-symbols-outlined">
																			{resolveNodeTypeIcon(nodeTypeMap.get(block.node_type_slug)?.icon ?? 'extension')}
																		</span>
																	</div>
																	<div>
																		<p class="text-sm font-semibold text-on-surface">
																			{nodeTypeMap.get(block.node_type_slug)?.name ?? blockLabel(block.node_type_slug)}
																		</p>
																		<p class="text-xs text-on-surface-variant">
																			{nodeTypeMap.get(block.node_type_slug)?.description ?? 'Routine block'}
																		</p>
																	</div>
																</div>
																<div class="flex items-center gap-2">
																	<span class="rounded bg-surface-container-high px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.18em] text-on-surface-variant">
																		#{index + 1}
																	</span>
																	<button
																		type="button"
																		class="inline-flex items-center gap-1 rounded-md border border-outline-variant/20 px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.16em] text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
																		onclick={(event) => {
																			event.stopPropagation();
																			openAddAfterBlock(block.client_id);
																		}}
																	>
																		<span class="material-symbols-outlined text-sm">add</span>
																		Below
																	</button>
																</div>
															</div>
															<BlockRenderer block={block} nodeType={nodeTypeMap.get(block.node_type_slug)} />
														</div>
													</div>
												</li>
											{/each}
										</ul>
									{:else}
										<div class="mt-3 rounded-md border border-dashed border-outline-variant/20 px-4 py-3 text-xs text-on-surface-variant">
											{group.blocks.length} blocks hidden in this section.
										</div>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				{:else if activeTab === 'preview'}
					<div class="space-y-3 sm:space-y-4 max-w-2xl mx-auto">
						<div class="rounded-xl border border-outline-variant/20 bg-surface-container-low px-4 py-3">
							<p class="text-sm font-semibold text-on-surface">Preview Routine</p>
							<p class="text-xs text-on-surface-variant">Read-only overview of your routine sequence as structured on the canvas.</p>
						</div>

						{#if blocks.length === 0}
							<div class="rounded-xl border border-dashed border-outline-variant/30 bg-surface-container-low px-6 py-12 text-center">
								<p class="text-sm font-semibold text-on-surface">No blocks to preview</p>
								<p class="mt-1 text-xs text-on-surface-variant">Switch to the Editor tab to add exercises, sections, or progression blocks.</p>
								<button
									type="button"
									class="mt-4 rounded-xl bg-primary px-4 py-2 text-xs font-bold text-on-primary-fixed shadow-sm hover:opacity-90"
									onclick={() => (activeTab = 'editor')}
								>
									Open Editor
								</button>
							</div>
						{:else}
							{#each blockGroups as group (group.id)}
								<div class="rounded-xl border border-outline-variant/20 bg-surface-container-low p-3 sm:p-4 min-w-0">
									<div class="flex items-center justify-between gap-2.5 sm:gap-3 px-1 py-1 min-w-0">
										<div class="min-w-0 flex-1">
											<div class="flex flex-wrap items-center gap-1.5 sm:gap-2">
												<p class="text-sm sm:text-base font-bold text-on-surface break-words">{group.title}</p>
												<span class="shrink-0 rounded bg-surface-container-high px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-tertiary">{group.kind}</span>
											</div>
											<p class="mt-0.5 text-xs text-on-surface-variant truncate">{group.subtitle || `${group.blocks.length} blocks`}</p>
										</div>
										<button
											type="button"
											class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-surface-container text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface cursor-pointer"
											aria-label={isSectionCollapsed(group) ? 'Expand section' : 'Collapse section'}
											onclick={() => toggleSection(group)}
										>
											<span class="material-symbols-outlined text-base">{isSectionCollapsed(group) ? 'unfold_more' : 'unfold_less'}</span>
										</button>
									</div>
									{#if !isSectionCollapsed(group)}
										<div class="mt-3 space-y-2 sm:space-y-2.5 sm:border-l-2 sm:border-outline-variant/30 sm:pl-3 min-w-0">
											{#each group.blocks as block (block.client_id)}
												{@const index = blocks.findIndex((candidate) => candidate.client_id === block.client_id)}
												{#if block.node_type_slug === 'rest'}
													<div class="rounded-lg bg-surface-container-lowest/50 border border-white/5 px-2.5 py-1.5 min-w-0">
														<BlockRenderer block={block} nodeType={nodeTypeMap.get(block.node_type_slug)} />
													</div>
												{:else}
													<div class="rounded-xl border border-white/5 bg-surface-container p-3 sm:p-4 min-w-0">
														<div class="mb-2 flex items-center gap-2.5 text-xs uppercase tracking-[0.16em] text-on-surface-variant">
															<span class="font-bold text-primary">#{index + 1}</span>
															<span class="truncate">{nodeTypeMap.get(block.node_type_slug)?.name ?? blockLabel(block.node_type_slug)}</span>
														</div>
														<BlockRenderer block={block} nodeType={nodeTypeMap.get(block.node_type_slug)} />
													</div>
												{/if}
											{/each}
										</div>
									{:else}
										<div class="mt-2.5 rounded-lg border border-dashed border-outline-variant/20 px-3 py-2 text-xs text-on-surface-variant">
											{group.blocks.length} blocks hidden in this section.
										</div>
									{/if}
								</div>
							{/each}
						{/if}
					</div>
				{:else}
					<div class="space-y-3">
						<div class="rounded-md border border-outline-variant/20 bg-surface-container-low px-4 py-3">
							<p class="text-sm font-semibold text-on-surface">History</p>
							<p class="text-xs text-on-surface-variant">Manual saves append a version snapshot to this timeline.</p>
						</div>
						{#if versions.length === 0}
							<div class="rounded-md border border-dashed border-outline-variant/30 bg-surface-container-low px-8 py-12 text-center text-sm text-on-surface-variant">
								No saved versions yet. Use <span class="font-semibold text-on-surface">Save Routine</span> to capture one.
							</div>
						{:else}
							<ul class="space-y-3">
								{#each versions as version}
									<li class="rounded-md border border-outline-variant/20 bg-surface-container p-4">
										<div class="flex items-start justify-between gap-4">
											<div>
												<p class="text-sm font-semibold text-on-surface">Version {version.version_number}</p>
												<p class="mt-1 text-xs text-on-surface-variant">{version.commit_message || 'Manual save'}</p>
											</div>
											<div class="text-right">
												<p class="text-xs text-on-surface-variant">
													{new Date(version.created_at).toLocaleString()}
												</p>
												<button
													type="button"
													class="mt-3 rounded-md border border-primary/20 bg-primary/10 px-3 py-2 text-xs font-semibold text-primary transition-colors hover:bg-primary/20 disabled:cursor-not-allowed disabled:opacity-60"
													onclick={() => void restoreVersion(version)}
													disabled={restoringVersionID === version.id}
												>
													{restoringVersionID === version.id ? 'Restoring...' : 'Restore'}
												</button>
											</div>
										</div>
										<p class="mt-3 text-sm text-on-surface-variant">
											{blockSnapshotSummary(
												Array.isArray(version.snapshot.blocks)
													? (version.snapshot.blocks as WorkflowBlockApi[]).map((block, index) => toDraftBlock(block, index))
													: []
											)}
										</p>
									</li>
								{/each}
							</ul>
						{/if}
					</div>
				{/if}
			</section>

			<aside class={`rounded-md border bg-surface-container transition-all xl:sticky xl:top-[120px] xl:h-[calc(100vh-150px)] ${
				selectedBlock ? 'border-outline-variant/20' : 'border-dashed border-outline-variant/25'
			}`}>
				{#if selectedBlock}
					<div class="flex h-full flex-col">
						<div class="border-b border-outline-variant/20 px-5 py-4">
							<div class="flex items-center justify-between gap-3">
								<div>
									<p class="text-sm font-semibold text-on-surface">Block Properties</p>
									<p class="text-xs text-on-surface-variant">
										{nodeTypeMap.get(selectedBlock.node_type_slug)?.name ?? blockLabel(selectedBlock.node_type_slug)}
									</p>
								</div>
								<button
									type="button"
									class="flex h-9 w-9 items-center justify-center rounded-md text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
									onclick={() => (selectedBlockId = null)}
								>
									<span class="material-symbols-outlined">close</span>
								</button>
							</div>
						</div>

						<div class="flex-1 space-y-5 overflow-y-auto px-5 py-5">
							{#if selectedBlock.node_type_slug === 'section'}
								<div class="space-y-5">
									<div class="space-y-2">
										<label for="section-title" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Section title</label>
										<input
											id="section-title"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.title === 'string' ? selectedBlock.data.title : typeof selectedBlock.data.label === 'string' ? selectedBlock.data.label : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'title', (event.currentTarget as HTMLInputElement).value)}
											placeholder="Day 1 - Squat"
										/>
									</div>

									<div class="space-y-2">
										<label for="section-subtitle" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Subtitle</label>
										<input
											id="section-subtitle"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.subtitle === 'string' ? selectedBlock.data.subtitle : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'subtitle', (event.currentTarget as HTMLInputElement).value)}
											placeholder="Main lower-body strength day"
										/>
									</div>

									<div class="grid gap-3 md:grid-cols-2">
										<div class="space-y-2">
											<label for="section-kind" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Kind</label>
											<select
												id="section-kind"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.kind === 'string' ? selectedBlock.data.kind : 'section'}
												onchange={(event) => updateBlockField(selectedBlock.client_id, 'kind', (event.currentTarget as HTMLSelectElement).value)}
											>
												<option value="day">Day</option>
												<option value="section">Section</option>
												<option value="warmup">Warm-up</option>
												<option value="accessory">Accessory</option>
												<option value="conditioning">Conditioning</option>
											</select>
										</div>

										<div class="space-y-2">
											<label for="section-collapsed" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Initial state</label>
											<select
												id="section-collapsed"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={selectedBlock.data.collapsed === true ? 'collapsed' : 'expanded'}
												onchange={(event) => updateBlockField(selectedBlock.client_id, 'collapsed', (event.currentTarget as HTMLSelectElement).value === 'collapsed')}
											>
												<option value="expanded">Expanded</option>
												<option value="collapsed">Collapsed</option>
											</select>
										</div>
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'exercise'}
								<div class="space-y-5">
									<div class="space-y-2">
										<label for="exercise-name" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Exercise</label>
										<input
											id="exercise-name"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.exercise_name === 'string' ? selectedBlock.data.exercise_name : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'exercise_name', (event.currentTarget as HTMLInputElement).value)}
											placeholder="Search exercise"
										/>
									</div>

									<div class="grid grid-cols-2 gap-3">
										<div class="space-y-2">
											<label for="exercise-sets" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Sets</label>
											<input
												id="exercise-sets"
												type="number"
												min="1"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.sets === 'number' ? selectedBlock.data.sets : ''}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'sets', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
										<div class="space-y-2">
											<label for="exercise-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Reps</label>
											<input
												id="exercise-reps"
												type="text"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.reps === 'string' ? selectedBlock.data.reps : typeof selectedBlock.data.reps === 'number' ? String(selectedBlock.data.reps) : ''}
												oninput={(event) => {
													const val = (event.currentTarget as HTMLInputElement).value;
													updateBlockField(selectedBlock.client_id, 'reps', val);
													const currentProg = selectedBlock.data.progression && typeof selectedBlock.data.progression === 'object'
														? (selectedBlock.data.progression as Record<string, any>)
														: null;
													const rangeMatch = val.match(/(\d+)\s*[-–]\s*(\d+)/);
													if (rangeMatch && currentProg?.type === 'double') {
														updateBlockProgression(selectedBlock.client_id, {
															min_reps: Number(rangeMatch[1]),
															max_reps: Number(rangeMatch[2])
														});
													}
												}}
												placeholder="10 or 8-12"
											/>
										</div>
									</div>

									<div class="grid grid-cols-[1fr_110px] gap-3">
										<div class="space-y-2">
											<label for="exercise-load-value" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Load Target</label>
											<input
												id="exercise-load-value"
												type="number"
												step="0.5"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.load_value === 'number'
													? selectedBlock.data.load_value
													: (typeof selectedBlock.data.load === 'number'
														? selectedBlock.data.load
														: (typeof selectedBlock.data.start_load === 'number'
															? selectedBlock.data.start_load
															: ''))}
												oninput={(event) => {
													const val = Number((event.currentTarget as HTMLInputElement).value);
													updateBlockField(selectedBlock.client_id, 'load_value', val);
													if (!selectedBlock.data.load_unit) {
														updateBlockField(selectedBlock.client_id, 'load_unit', 'kg');
													}
												}}
												placeholder="85"
											/>
										</div>
										<div class="space-y-2">
											<label for="exercise-load-unit" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Unit</label>
											<select
												id="exercise-load-unit"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.load_unit === 'string' ? selectedBlock.data.load_unit : 'kg'}
												onchange={(event) => updateBlockField(selectedBlock.client_id, 'load_unit', (event.currentTarget as HTMLSelectElement).value)}
											>
												<option value="kg">kg</option>
												<option value="lb">lb</option>
												<option value="percent_1rm">% 1RM</option>
											</select>
										</div>
									</div>

									<div class="space-y-2">
										<label for="exercise-rest-seconds" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Rest between sets (seconds)</label>
										<input
											id="exercise-rest-seconds"
											type="number"
											min="0"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.rest_seconds === 'number' ? selectedBlock.data.rest_seconds : 90}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'rest_seconds', Number((event.currentTarget as HTMLInputElement).value))}
										/>
									</div>

									<div class="space-y-2">
										<label for="exercise-notes" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Notes</label>
										<textarea
											id="exercise-notes"
											class="min-h-28 w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											placeholder="Add coaching cues..."
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'notes', (event.currentTarget as HTMLTextAreaElement).value)}
										>{typeof selectedBlock.data.notes === 'string' ? selectedBlock.data.notes : ''}</textarea>
									</div>

									<!-- Overload & Progression Strategy -->
									{#if true}
										{@const prog = (selectedBlock.data.progression && typeof selectedBlock.data.progression === 'object'
											? (selectedBlock.data.progression as Record<string, any>)
											: typeof selectedBlock.data.increment === 'number'
												? { type: 'linear', increment: selectedBlock.data.increment }
												: { type: 'none' })}
										<div class="rounded-xl border border-primary/25 bg-surface-container-low p-4 space-y-4">
											<div class="flex items-center justify-between">
												<div class="flex items-center gap-2">
													<span class="material-symbols-outlined text-primary text-base">trending_up</span>
													<span class="text-xs font-bold uppercase tracking-wider text-primary">Progression Strategy</span>
												</div>
												<span class="text-[11px] font-semibold text-on-surface-variant">Auto-overload</span>
											</div>

											<div class="space-y-2">
												<label for="exercise-prog-type" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Strategy Model</label>
												<select
													id="exercise-prog-type"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={prog.type || 'none'}
													onchange={(event) => {
														const val = (event.currentTarget as HTMLSelectElement).value;
														let minR = prog.min_reps;
														let maxR = prog.max_reps;
														if (val === 'double' && (!minR || !maxR)) {
															const rangeMatch = String(selectedBlock.data.reps || '').match(/(\d+)\s*[-–]\s*(\d+)/);
															if (rangeMatch) {
																minR = Number(rangeMatch[1]);
																maxR = Number(rangeMatch[2]);
															} else {
																const singleNum = Number(selectedBlock.data.reps);
																if (!isNaN(singleNum) && singleNum > 0) {
																	minR = singleNum;
																	maxR = singleNum + 4;
																} else {
																	minR = 8;
																	maxR = 12;
																}
															}
															updateBlockField(selectedBlock.client_id, 'reps', `${minR}-${maxR}`);
														}
														updateBlockProgression(selectedBlock.client_id, {
															type: val,
															increment: val === 'linear' || val === 'double' ? (prog.increment ?? 2.5) : undefined,
															min_reps: val === 'double' ? (minR ?? 8) : undefined,
															max_reps: val === 'double' ? (maxR ?? 12) : undefined,
															target_rpe: val === 'rpe' ? (prog.target_rpe ?? 8) : undefined
														});
													}}
												>
													<option value="none">None (Fixed Load)</option>
													<option value="linear">Linear Progression (+kg each session)</option>
													<option value="double">Double Progression (Progress Reps ➔ Weight)</option>
													<option value="rpe">Autoregulated (Target RPE / RIR)</option>
												</select>
											</div>

											{#if prog.type === 'linear'}
												<div class="space-y-3 pt-1 border-t border-outline-variant/15">
													<div class="grid grid-cols-2 gap-3">
														<div class="space-y-1.5">
															<label for="prog-increment" class="text-xs font-medium text-on-surface-variant">Increment ({selectedBlock.data.load_unit || 'kg'})</label>
															<input
																id="prog-increment"
																type="number"
																step="0.5"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-1.5 text-sm text-on-surface outline-none"
																value={prog.increment ?? 2.5}
																oninput={(event) => updateBlockProgression(selectedBlock.client_id, { increment: Number((event.currentTarget as HTMLInputElement).value) })}
															/>
														</div>
														<div class="space-y-1.5">
															<label for="prog-deload" class="text-xs font-medium text-on-surface-variant">Deload on stall (%)</label>
															<input
																id="prog-deload"
																type="number"
																placeholder="10"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-1.5 text-sm text-on-surface outline-none"
																value={prog.deload_percent ?? ''}
																oninput={(event) => updateBlockProgression(selectedBlock.client_id, { deload_percent: Number((event.currentTarget as HTMLInputElement).value) || undefined })}
															/>
														</div>
													</div>
													<p class="text-[11px] text-on-surface-variant leading-relaxed">
														💡 <strong>How it works:</strong> If you successfully complete all {selectedBlock.data.sets || 3} sets, the next session will automatically suggest +{prog.increment ?? 2.5} {selectedBlock.data.load_unit || 'kg'}.
													</p>
												</div>
											{:else if prog.type === 'double'}
												<div class="space-y-3 pt-1 border-t border-outline-variant/15">
													<div class="grid grid-cols-3 gap-2">
														<div class="space-y-1.5">
															<label for="prog-min-reps" class="text-xs font-medium text-on-surface-variant">Min Reps</label>
															<input
																id="prog-min-reps"
																type="number"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
																value={prog.min_reps ?? 8}
																oninput={(event) => {
																	const minVal = Number((event.currentTarget as HTMLInputElement).value) || 8;
																	const maxVal = prog.max_reps ?? 12;
																	updateBlockProgression(selectedBlock.client_id, { min_reps: minVal });
																	updateBlockField(selectedBlock.client_id, 'reps', `${minVal}-${maxVal}`);
																}}
															/>
														</div>
														<div class="space-y-1.5">
															<label for="prog-max-reps" class="text-xs font-medium text-on-surface-variant">Top Reps</label>
															<input
																id="prog-max-reps"
																type="number"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
																value={prog.max_reps ?? 12}
																oninput={(event) => {
																	const minVal = prog.min_reps ?? 8;
																	const maxVal = Number((event.currentTarget as HTMLInputElement).value) || 12;
																	updateBlockProgression(selectedBlock.client_id, { max_reps: maxVal });
																	updateBlockField(selectedBlock.client_id, 'reps', `${minVal}-${maxVal}`);
																}}
															/>
														</div>
														<div class="space-y-1.5">
															<label for="prog-double-inc" class="text-xs font-medium text-on-surface-variant">+ Weight</label>
															<input
																id="prog-double-inc"
																type="number"
																step="0.5"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
																value={prog.increment ?? 2.5}
																oninput={(event) => updateBlockProgression(selectedBlock.client_id, { increment: Number((event.currentTarget as HTMLInputElement).value) })}
															/>
														</div>
													</div>
													<p class="text-[11px] text-on-surface-variant leading-relaxed">
														💡 <strong>Double Progression:</strong> Keep the load fixed and progress reps from {prog.min_reps ?? 8} to {prog.max_reps ?? 12}. Upon achieving {selectedBlock.data.sets || 3}x{prog.max_reps ?? 12}, increase +{prog.increment ?? 2.5} {selectedBlock.data.load_unit || 'kg'} and reset to {prog.min_reps ?? 8} reps.
													</p>
												</div>
											{:else if prog.type === 'rpe'}
												<div class="space-y-3 pt-1 border-t border-outline-variant/15">
													<div class="grid grid-cols-2 gap-3">
														<div class="space-y-1.5">
															<label for="prog-rpe" class="text-xs font-medium text-on-surface-variant">Target RPE (1-10)</label>
															<input
																id="prog-rpe"
																type="number"
																step="0.5"
																min="5"
																max="10"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-1.5 text-sm text-on-surface outline-none"
																value={prog.target_rpe ?? 8}
																oninput={(event) => updateBlockProgression(selectedBlock.client_id, { target_rpe: Number((event.currentTarget as HTMLInputElement).value) })}
															/>
														</div>
														<div class="space-y-1.5">
															<label for="prog-rir" class="text-xs font-medium text-on-surface-variant">Reps in Reserve (RIR)</label>
															<input
																id="prog-rir"
																type="number"
																min="0"
																max="5"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-1.5 text-sm text-on-surface outline-none"
																value={prog.target_rir ?? 2}
																oninput={(event) => updateBlockProgression(selectedBlock.client_id, { target_rir: Number((event.currentTarget as HTMLInputElement).value) })}
															/>
														</div>
													</div>
													<p class="text-[11px] text-on-surface-variant leading-relaxed">
														💡 <strong>Autoregulation:</strong> Load is autoregulated based on perceived exertion. Increase load if RPE is below target; maintain or reduce if fatigue is elevated.
													</p>
												</div>
											{/if}
										</div>
									{/if}

									<!-- Equipment Limit (Home Gym) -->
									<div class="border-t border-outline-variant/10 pt-1">
										<details class="group" open={typeof selectedBlock.data.max_load === 'number' && selectedBlock.data.max_load > 0}>
											<summary class="flex items-center justify-between cursor-pointer list-none text-xs font-bold uppercase tracking-wider text-on-surface-variant transition-colors hover:text-on-surface">
												<span class="flex items-center gap-1.5">
													<span class="material-symbols-outlined text-base">fitness_center</span>
													Equipment Limit (Home Gym)
												</span>
												<span class="material-symbols-outlined text-base transition-transform group-open:rotate-180">expand_more</span>
											</summary>
											<div class="mt-3 grid gap-3 md:grid-cols-2 pt-1">
												<div class="space-y-1.5">
													<label for="exercise-max-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Max Equipment Load</label>
													<input
														id="exercise-max-load"
														type="number"
														step="0.5"
														min="0"
														placeholder="e.g. 72 kg"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.max_load === 'number' ? selectedBlock.data.max_load : ''}
														oninput={(event) => {
															const val = (event.currentTarget as HTMLInputElement).value;
															updateBlockField(selectedBlock.client_id, 'max_load', val === '' ? null : Number(val));
														}}
													/>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Total plate + barbell capacity available.</span>
												</div>
												<div class="space-y-1.5">
													<label for="exercise-on-max-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">When Max Reached</label>
													<select
														id="exercise-on-max-load"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.on_max_load === 'string' && selectedBlock.data.on_max_load ? selectedBlock.data.on_max_load : 'expand_reps'}
														onchange={(event) => {
															const val = (event.currentTarget as HTMLSelectElement).value;
															updateBlockField(selectedBlock.client_id, 'on_max_load', val);
														}}
													>
														<option value="expand_reps">Auto Rep Progression (Add reps at max load)</option>
														<option value="maintain">Maintain Load &amp; Reps (Hold steady)</option>
													</select>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Caps weight and auto-progresses target reps.</span>
												</div>
											</div>
										</details>
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'exercise_timed'}
								<div class="space-y-5">
									<div class="space-y-2">
										<label for="timed-exercise-name" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Exercise name</label>
										<input
											id="timed-exercise-name"
											type="text"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.exercise_name === 'string' ? selectedBlock.data.exercise_name : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'exercise_name', (event.currentTarget as HTMLInputElement).value)}
										/>
									</div>
									<div class="space-y-2">
										<label for="timed-duration" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Duration (seconds)</label>
										<input
											id="timed-duration"
											type="number"
											min="5"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.duration === 'number' ? selectedBlock.data.duration : 30}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'duration', Number((event.currentTarget as HTMLInputElement).value))}
										/>
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'linear_progression'}
								{@const currentRule = resolveLinearRule(selectedBlock.data)}
								{@const isLinearSimple = currentRule === 'add_each_session' || currentRule === 'add_weekly'}
								{@const isDoubleProgression = currentRule === 'double_progression'}
								{@const isGzclp = currentRule.startsWith('gzclp_')}
								{@const isCustom = currentRule === 'custom'}
								{@const isManual = currentRule === 'manual'}
								<div class="space-y-5">
									<div class="space-y-2">
										<label for="linear-exercise-name" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Exercise name</label>
										<input
											id="linear-exercise-name"
											type="text"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.exercise_name === 'string' ? selectedBlock.data.exercise_name : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'exercise_name', (event.currentTarget as HTMLInputElement).value)}
										/>
									</div>

									<div class="grid grid-cols-2 gap-3">
										<div class="space-y-2">
											<label for="linear-sets" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Sets</label>
											<input
												id="linear-sets"
												type="number"
												min="1"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.sets === 'number' ? selectedBlock.data.sets : 3}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'sets', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
										<div class="space-y-2">
											<label for="linear-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Reps</label>
											<input
												id="linear-reps"
												type="text"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.reps === 'string' ? selectedBlock.data.reps : '5'}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'reps', (event.currentTarget as HTMLInputElement).value)}
											/>
										</div>
									</div>

									<div class="grid grid-cols-[1fr_110px] gap-3">
										<div class="space-y-2">
											<label for="linear-start-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Current load</label>
											<input
												id="linear-start-load"
												type="number"
												step="0.5"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.start_load === 'number'
													? selectedBlock.data.start_load
													: (typeof selectedBlock.data.load === 'number'
														? selectedBlock.data.load
														: (typeof selectedBlock.data.load_value === 'number'
															? selectedBlock.data.load_value
															: ''))}
												oninput={(event) => {
													const val = Number((event.currentTarget as HTMLInputElement).value);
													updateBlockField(selectedBlock.client_id, 'start_load', val);
													if (!selectedBlock.data.load_unit) {
														updateBlockField(selectedBlock.client_id, 'load_unit', 'kg');
													}
												}}
											/>
										</div>
										<div class="space-y-2">
											<label for="linear-load-unit" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Unit</label>
											<select
												id="linear-load-unit"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.load_unit === 'string' ? selectedBlock.data.load_unit : 'kg'}
												onchange={(event) => updateBlockField(selectedBlock.client_id, 'load_unit', (event.currentTarget as HTMLSelectElement).value)}
											>
												<option value="kg">kg</option>
												<option value="lb">lb</option>
												<option value="percent_1rm">% 1RM</option>
											</select>
										</div>
									</div>

									<div class="grid gap-3 md:grid-cols-2">
										<div class="space-y-2">
											<label for="linear-increment" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Increment</label>
											<input
												id="linear-increment"
												type="number"
												step="0.5"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.increment === 'number' ? selectedBlock.data.increment : 2.5}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'increment', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
										<div class="space-y-2">
											<label for="linear-rest-seconds" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Suggested rest</label>
											<input
												id="linear-rest-seconds"
												type="number"
												min="0"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.rest_seconds === 'number' ? selectedBlock.data.rest_seconds : 120}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'rest_seconds', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
									</div>

									<div class="space-y-2">
										<label for="linear-rule" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Progression rule</label>
										<select
											id="linear-rule"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={currentRule}
											onchange={(event) => handleLinearRuleChange(selectedBlock.client_id, (event.currentTarget as HTMLSelectElement).value)}
										>
											<optgroup label="GZCLP Standard (Default)">
												<option value="gzclp_standard_t1">GZCLP T1 (3x5+ → 5x3+ → 6x2+)</option>
												<option value="gzclp_standard_t2">GZCLP T2 (3x10 → 3x8 → 3x6)</option>
												<option value="gzclp_standard_t3">GZCLP T3 (3x15+, AMRAP ≥ 25)</option>
												<option value="gzclp_custom">GZCLP Custom (Customize stages &amp; reset)</option>
											</optgroup>
											<optgroup label="Standard Linear (Add weight)">
												<option value="add_each_session">Add weight each session (+{typeof selectedBlock.data.increment === 'number' ? selectedBlock.data.increment : 2.5} {selectedBlock.data.load_unit || 'kg'})</option>
												<option value="add_weekly">Add weight weekly</option>
											</optgroup>
											<optgroup label="Double Progression (Reps first, then load)">
												<option value="double_progression">Double progression (Rep range)</option>
											</optgroup>
											<optgroup label="Manual">
												<option value="manual">Manual (No automated progression)</option>
											</optgroup>
										</select>
									</div>

									{#if isLinearSimple}
										<div class="rounded-xl border border-outline-variant/15 bg-surface-container-low p-4 space-y-3">
											<div class="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-secondary">
												<span class="material-symbols-outlined text-base">sync_problem</span>
												Stall &amp; Failure Handling
											</div>
											<p class="text-xs text-on-surface-variant leading-relaxed">
												What to do if you fail to complete all prescribed sets and reps:
											</p>
											<div class="space-y-1.5">
												<label for="linear-simple-stall" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Action on 3 consecutive stalls</label>
												<select
													id="linear-simple-stall"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.reset_percent === 'number' ? String(selectedBlock.data.reset_percent) : '0.9'}
													onchange={(event) => {
														const val = (event.currentTarget as HTMLSelectElement).value;
														updateBlockField(selectedBlock.client_id, 'reset_percent', val === '1.0' ? null : Number(val));
													}}
												>
													<option value="0.9">Deload -10% of working weight &amp; build back up</option>
													<option value="0.85">Deload -15% of working weight &amp; build back up</option>
													<option value="0.8">Deload -20% of working weight &amp; build back up</option>
													<option value="1.0">Keep same weight (keep retrying)</option>
												</select>
											</div>
										</div>
									{:else if isDoubleProgression}
										<div class="rounded-xl border border-primary/20 bg-primary/5 p-4 space-y-3">
											<div class="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-primary">
												<span class="material-symbols-outlined text-base">repeat</span>
												Double Progression Settings
											</div>
											<p class="text-xs text-on-surface-variant leading-relaxed">
												Progress in reps first until you hit the top of the range across all sets, then increase load.
											</p>
											<div class="grid grid-cols-2 gap-3">
												<div class="space-y-1.5">
													<label for="dp-min-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Min Reps (Floor)</label>
													<input
														id="dp-min-reps"
														type="number"
														min="1"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.min_reps === 'number' ? selectedBlock.data.min_reps : 8}
														oninput={(event) => updateBlockField(selectedBlock.client_id, 'min_reps', Number((event.currentTarget as HTMLInputElement).value))}
													/>
												</div>
												<div class="space-y-1.5">
													<label for="dp-max-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Max Reps (Target)</label>
													<input
														id="dp-max-reps"
														type="number"
														min="1"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.max_reps === 'number' ? selectedBlock.data.max_reps : 12}
														oninput={(event) => updateBlockField(selectedBlock.client_id, 'max_reps', Number((event.currentTarget as HTMLInputElement).value))}
													/>
												</div>
											</div>
											<div class="rounded-lg bg-surface-container-high/60 p-2.5 text-[11px] text-on-surface-variant leading-relaxed">
												🎯 <strong>Progression logic:</strong> Aim for {selectedBlock.data.min_reps ?? 8}–{selectedBlock.data.max_reps ?? 12} reps each set. When all sets hit {selectedBlock.data.max_reps ?? 12} reps, load increases by +{selectedBlock.data.increment ?? 2.5} {selectedBlock.data.load_unit || 'kg'} next session and reps reset to {selectedBlock.data.min_reps ?? 8}.
											</div>
										</div>
									{:else if isGzclp}
										<div class="rounded-xl border border-secondary/20 bg-secondary/5 p-4 space-y-3">
											<div class="flex items-center justify-between">
												<div class="flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-secondary">
													<span class="material-symbols-outlined text-base">route</span>
													GZCLP Progression Rules
												</div>
												<span class="rounded bg-secondary/15 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-secondary">
													Preset Active
												</span>
											</div>

											{#if currentRule === 'gzclp_standard_t1'}
												<div class="space-y-2 text-xs">
													<div class="flex items-center gap-2 rounded-lg bg-surface-container-high/80 p-2">
														<span class="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-primary/20 text-[11px] font-bold text-primary">1</span>
														<span class="text-on-surface font-semibold">Stage 1: 3 sets × 5+ reps</span>
													</div>
													<div class="flex items-center gap-2 rounded-lg bg-surface-container-high/80 p-2">
														<span class="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-secondary/20 text-[11px] font-bold text-secondary">2</span>
														<span class="text-on-surface font-semibold">Stage 2 (on fail): 5 sets × 3+ reps</span>
													</div>
													<div class="flex items-center gap-2 rounded-lg bg-surface-container-high/80 p-2">
														<span class="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-tertiary/20 text-[11px] font-bold text-tertiary">3</span>
														<span class="text-on-surface font-semibold">Stage 3 (on fail): 6 sets × 2+ reps</span>
													</div>
													<p class="text-[11px] text-on-surface-variant pt-1">
														On failing 6x2+: reset load by -15% and return to Stage 1 (3x5+).
													</p>
												</div>
											{:else if currentRule === 'gzclp_standard_t2'}
												<div class="space-y-2 text-xs">
													<div class="flex items-center gap-2 rounded-lg bg-surface-container-high/80 p-2">
														<span class="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-primary/20 text-[11px] font-bold text-primary">1</span>
														<span class="text-on-surface font-semibold">Stage 1: 3 sets × 10 reps</span>
													</div>
													<div class="flex items-center gap-2 rounded-lg bg-surface-container-high/80 p-2">
														<span class="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-secondary/20 text-[11px] font-bold text-secondary">2</span>
														<span class="text-on-surface font-semibold">Stage 2 (on fail): 3 sets × 8 reps</span>
													</div>
													<div class="flex items-center gap-2 rounded-lg bg-surface-container-high/80 p-2">
														<span class="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-tertiary/20 text-[11px] font-bold text-tertiary">3</span>
														<span class="text-on-surface font-semibold">Stage 3 (on fail): 3 sets × 6 reps</span>
													</div>
													<p class="text-[11px] text-on-surface-variant pt-1">
														On failing 3x6: reset load by -15% and return to Stage 1 (3x10).
													</p>
												</div>
											{:else if currentRule === 'gzclp_standard_t3'}
												<div class="rounded-lg bg-surface-container-high/80 p-3 space-y-1 text-xs">
													<p class="font-bold text-on-surface">Target Scheme: 3 sets × 15+ reps</p>
													<p class="text-[11px] text-on-surface-variant leading-relaxed">
														Weight advances only when the final AMRAP set hits <span class="font-bold text-primary">25+ reps</span>.
													</p>
												</div>
											{:else if currentRule === 'gzclp_custom'}
												<div class="rounded-lg bg-surface-container-high/80 p-3 space-y-1 text-xs">
													<p class="font-bold text-on-surface">GZCLP Custom Scheme</p>
													<p class="text-[11px] text-on-surface-variant leading-relaxed">
														Configure custom stages, reps, and reset percentage below.
													</p>
												</div>
											{/if}

											<div class="pt-1">
												<button
													type="button"
													class="inline-flex items-center gap-1 text-[11px] font-semibold text-secondary hover:underline cursor-pointer"
													onclick={() => {
														showAdvancedProgression = !showAdvancedProgression;
													}}
												>
													<span class="material-symbols-outlined text-sm">
														{showAdvancedProgression || currentRule === 'gzclp_custom' ? 'expand_less' : 'tune'}
													</span>
													{showAdvancedProgression || currentRule === 'gzclp_custom' ? 'Hide stage overrides' : 'Customize stages & reset percentage'}
												</button>
											</div>

											{#if showAdvancedProgression || currentRule === 'gzclp_custom'}
												<div class="pt-3 border-t border-outline-variant/15 space-y-3">
													<div class="space-y-1.5">
														<label for="linear-fail-sequence" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Fail sequence (Stages)</label>
														<input
															id="linear-fail-sequence"
															type="text"
															placeholder="e.g. 5x3+ -> 6x2+ or 3x5+ -> 5x3+ -> 6x2+"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.fail_sequence === 'string' ? selectedBlock.data.fail_sequence : ''}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'fail_sequence', (event.currentTarget as HTMLInputElement).value)}
														/>
														<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Separate stages with arrows (-&gt;). Rotates sets x reps on session failure.</span>
													</div>
													<div class="grid gap-3 md:grid-cols-2">
														<div class="space-y-1.5">
															<label for="linear-reset-percent" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Reset on Final Failure</label>
															<select
																id="linear-reset-percent"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
																value={typeof selectedBlock.data.reset_percent === 'number' ? String(selectedBlock.data.reset_percent) : '0.85'}
																onchange={(event) => updateBlockField(selectedBlock.client_id, 'reset_percent', Number((event.currentTarget as HTMLSelectElement).value))}
															>
																<option value="0.9">Deload -10% of failed load</option>
																<option value="0.85">Deload -15% of failed load (Standard GZCLP)</option>
																<option value="0.8">Deload -20% of failed load</option>
																<option value="0.75">Deload -25% of failed load</option>
															</select>
														</div>
														<div class="space-y-1.5">
															<label for="linear-min-amrap" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Min AMRAP Reps (T3)</label>
															<input
																id="linear-min-amrap"
																type="number"
																min="1"
																placeholder="e.g. 25"
																class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
																value={typeof selectedBlock.data.min_amrap_reps === 'number' ? selectedBlock.data.min_amrap_reps : ''}
																oninput={(event) => {
																	const val = (event.currentTarget as HTMLInputElement).value;
																	updateBlockField(selectedBlock.client_id, 'min_amrap_reps', val === '' ? null : Number(val));
																}}
															/>
														</div>
													</div>
												</div>
											{/if}
										</div>
									{:else if isManual}
										<div class="rounded-xl border border-outline-variant/15 bg-surface-container-low p-3.5 text-xs text-on-surface-variant leading-relaxed">
											ℹ️ <strong>Manual mode:</strong> No automated weight or rep progression is scheduled. You have full freedom to adjust load and reps during your workout.
										</div>
									{/if}

									<div class="border-t border-outline-variant/10 pt-3">
										<details class="group">
											<summary class="flex items-center justify-between cursor-pointer list-none text-xs font-bold uppercase tracking-wider text-on-surface-variant transition-colors hover:text-on-surface">
												<span class="flex items-center gap-1.5">
													<span class="material-symbols-outlined text-base">straighten</span>
													Rounding &amp; Scheduled Deload
												</span>
												<span class="material-symbols-outlined text-base transition-transform group-open:rotate-180">expand_more</span>
											</summary>
											<div class="mt-3 grid gap-3 md:grid-cols-3 pt-2">
												<div class="space-y-1.5">
													<label for="linear-rounding-precision" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Rounding</label>
													<select
														id="linear-rounding-precision"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.rounding_precision === 'number' ? selectedBlock.data.rounding_precision : ''}
														onchange={(event) => {
															const val = (event.currentTarget as HTMLSelectElement).value;
															updateBlockField(selectedBlock.client_id, 'rounding_precision', val === '' ? null : Number(val));
														}}
													>
														<option value="">No rounding</option>
														<option value="0.5">0.5 kg/lb</option>
														<option value="1">1.0 kg/lb</option>
														<option value="2.5">2.5 kg/lb</option>
														<option value="5">5.0 kg/lb</option>
													</select>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Rounding step for weight suggestions.</span>
												</div>
												<div class="space-y-1.5">
													<label for="linear-deload-weeks" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Deload Every</label>
													<input
														id="linear-deload-weeks"
														type="number"
														min="0"
														placeholder="e.g. 4 weeks"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.deload_weeks === 'number' ? selectedBlock.data.deload_weeks : ''}
														oninput={(event) => {
															const val = (event.currentTarget as HTMLInputElement).value;
															updateBlockField(selectedBlock.client_id, 'deload_weeks', val === '' ? null : Number(val));
														}}
													/>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Every X sessions. Keep 0 to disable.</span>
												</div>
												<div class="space-y-1.5">
													<label for="linear-deload-percent" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Deload Percent</label>
													<select
														id="linear-deload-percent"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.deload_percent === 'number' ? String(selectedBlock.data.deload_percent) : '0.9'}
														onchange={(event) => {
															const val = (event.currentTarget as HTMLSelectElement).value;
															updateBlockField(selectedBlock.client_id, 'deload_percent', val === '' ? null : Number(val));
														}}
													>
														<option value="0.9">Deload -10% (90% load)</option>
														<option value="0.85">Deload -15% (85% load)</option>
														<option value="0.8">Deload -20% (80% load)</option>
														<option value="0.7">Deload -30% (70% load)</option>
														<option value="0.6">Deload -40% (60% load)</option>
													</select>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Weight reduction during scheduled deload.</span>
												</div>
											</div>
										</details>
									</div>

									<div class="border-t border-outline-variant/10 pt-3">
										<details class="group" open={typeof selectedBlock.data.max_load === 'number' && selectedBlock.data.max_load > 0}>
											<summary class="flex items-center justify-between cursor-pointer list-none text-xs font-bold uppercase tracking-wider text-on-surface-variant transition-colors hover:text-on-surface">
												<span class="flex items-center gap-1.5">
													<span class="material-symbols-outlined text-base">fitness_center</span>
													Equipment Limit (Home Gym)
												</span>
												<span class="material-symbols-outlined text-base transition-transform group-open:rotate-180">expand_more</span>
											</summary>
											<div class="mt-3 grid gap-3 md:grid-cols-2 pt-2">
												<div class="space-y-1.5">
													<label for="linear-max-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Max Equipment Load</label>
													<input
														id="linear-max-load"
														type="number"
														step="0.5"
														min="0"
														placeholder="e.g. 72 kg"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.max_load === 'number' ? selectedBlock.data.max_load : ''}
														oninput={(event) => {
															const val = (event.currentTarget as HTMLInputElement).value;
															updateBlockField(selectedBlock.client_id, 'max_load', val === '' ? null : Number(val));
														}}
													/>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Total plate + barbell capacity available.</span>
												</div>
												<div class="space-y-1.5">
													<label for="linear-on-max-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">When Max Reached</label>
													<select
														id="linear-on-max-load"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.on_max_load === 'string' && selectedBlock.data.on_max_load ? selectedBlock.data.on_max_load : 'expand_reps'}
														onchange={(event) => {
															const val = (event.currentTarget as HTMLSelectElement).value;
															updateBlockField(selectedBlock.client_id, 'on_max_load', val);
														}}
													>
														<option value="expand_reps">Auto Rep Progression (Add reps at max load)</option>
														<option value="maintain">Maintain Load &amp; Reps (Hold steady)</option>
													</select>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Caps weight and auto-progresses target reps.</span>
												</div>
											</div>
										</details>
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'wave'}
								<div class="space-y-6">
									<div class="space-y-2">
										<label for="wave-exercise-name" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Exercise name</label>
										<input
											id="wave-exercise-name"
											type="text"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.exercise_name === 'string' ? selectedBlock.data.exercise_name : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'exercise_name', (event.currentTarget as HTMLInputElement).value)}
										/>
									</div>

									<div class="grid gap-4 md:grid-cols-2">
										<div class="space-y-2">
											<label for="wave-active-week" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Active week</label>
											<select
												id="wave-active-week"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.active_week === 'number' ? selectedBlock.data.active_week : 1}
												onchange={(event) => updateBlockField(selectedBlock.client_id, 'active_week', Number((event.currentTarget as HTMLSelectElement).value))}
											>
												{#each waveWeeks as week}
													<option value={week}>Week {week}</option>
												{/each}
											</select>
										</div>
										<div class="space-y-2">
											<label for="wave-rest-seconds" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Suggested rest (seconds)</label>
											<input
												id="wave-rest-seconds"
												type="number"
												min="0"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.rest_seconds === 'number' ? selectedBlock.data.rest_seconds : 120}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'rest_seconds', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
									</div>

									<div class="space-y-4">
										{#each waveWeeks as week}
											<div class="rounded-xl border border-outline-variant/20 bg-surface-container-high px-4 py-4">
												<p class="mb-3 text-xs font-semibold uppercase tracking-[0.18em] text-tertiary">Week {week}</p>
												<div class="grid gap-4 md:grid-cols-3">
													<div class="space-y-2">
														<label for={`wave-week-${week}-reps`} class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Reps</label>
														<input
															id={`wave-week-${week}-reps`}
															type="text"
															placeholder="5/5/5+"
															class="w-full rounded-md border border-outline-variant/20 bg-background px-3 py-2 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data[`week_${week}_reps`] === 'string' ? selectedBlock.data[`week_${week}_reps`] : ''}
															oninput={(event) => updateBlockField(selectedBlock.client_id, `week_${week}_reps`, (event.currentTarget as HTMLInputElement).value)}
														/>
													</div>
													<div class="space-y-2">
														<label for={`wave-week-${week}-intensity`} class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Intensity %</label>
														<input
															id={`wave-week-${week}-intensity`}
															type="text"
															placeholder="65/70/75"
															class="w-full rounded-md border border-outline-variant/20 bg-background px-3 py-2 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data[`week_${week}_intensity`] === 'string' ? selectedBlock.data[`week_${week}_intensity`] : ''}
															oninput={(event) => updateBlockField(selectedBlock.client_id, `week_${week}_intensity`, (event.currentTarget as HTMLInputElement).value)}
														/>
													</div>
													<div class="space-y-2">
														<label for={`wave-week-${week}-rpe`} class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">RPE</label>
														<input
															id={`wave-week-${week}-rpe`}
															type="text"
															placeholder="7/8/9"
															class="w-full rounded-md border border-outline-variant/20 bg-background px-3 py-2 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data[`week_${week}_rpe`] === 'string' ? selectedBlock.data[`week_${week}_rpe`] : ''}
															oninput={(event) => updateBlockField(selectedBlock.client_id, `week_${week}_rpe`, (event.currentTarget as HTMLInputElement).value)}
														/>
													</div>
												</div>
											</div>
										{/each}
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'repeat'}
								<div class="space-y-4">
									<div class="space-y-2">
										<label for="repeat-title" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Title</label>
										<input
											id="repeat-title"
											type="text"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.title === 'string' ? selectedBlock.data.title : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'title', (event.currentTarget as HTMLInputElement).value)}
											placeholder="Intervals or circuit title"
										/>
									</div>
									<div class="space-y-2">
										<label for="repeat-times" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Repeat count</label>
										<input
											id="repeat-times"
											type="number"
											min="1"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.times === 'number' ? selectedBlock.data.times : typeof selectedBlock.data.rounds === 'number' ? selectedBlock.data.rounds : 3}
											oninput={(event) => {
												const val = Number((event.currentTarget as HTMLInputElement).value);
												updateBlockField(selectedBlock.client_id, 'times', val);
												updateBlockField(selectedBlock.client_id, 'rounds', val);
											}}
										/>
									</div>
									<div class="space-y-2">
										<label for="repeat-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Protocol / Description</label>
										<input
											id="repeat-reps"
											type="text"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.reps === 'string' ? selectedBlock.data.reps : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'reps', (event.currentTarget as HTMLInputElement).value)}
											placeholder="e.g. 30s @ 50% Pace -> 15s Sprint MAX"
										/>
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'rest'}
								<div class="space-y-2">
									<label for="rest-duration" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Rest duration (seconds)</label>
									<input
										id="rest-duration"
										type="number"
										min="5"
										class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
										value={typeof selectedBlock.data.duration === 'number' ? selectedBlock.data.duration : 30}
										oninput={(event) => updateBlockField(selectedBlock.client_id, 'duration', Number((event.currentTarget as HTMLInputElement).value))}
									/>
								</div>
							{:else if selectedBlock.node_type_slug === 'superset'}
								{#snippet supersetEquipmentCap(idPrefix: string, maxKey: string, onMaxKey: string, currentMax: unknown, currentOnMax: unknown)}
									<div class="border-t border-outline-variant/10 pt-2">
										<details class="group" open={typeof currentMax === 'number' && currentMax > 0}>
											<summary class="flex items-center justify-between cursor-pointer list-none text-xs font-bold uppercase tracking-wider text-on-surface-variant transition-colors hover:text-on-surface">
												<span class="flex items-center gap-1.5">
													<span class="material-symbols-outlined text-base">fitness_center</span>
													Equipment Limit (Home Gym)
												</span>
												<span class="material-symbols-outlined text-base transition-transform group-open:rotate-180">expand_more</span>
											</summary>
											<div class="mt-3 grid gap-3 md:grid-cols-2 pt-1">
												<div class="space-y-1.5">
													<label for={`${idPrefix}-max-load`} class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Max Equipment Load</label>
													<input
														id={`${idPrefix}-max-load`}
														type="number"
														step="0.5"
														min="0"
														placeholder="e.g. 72"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof currentMax === 'number' ? currentMax : ''}
														oninput={(event) => {
															const val = (event.currentTarget as HTMLInputElement).value;
															updateBlockField(selectedBlock.client_id, maxKey, val === '' ? null : Number(val));
														}}
													/>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Total plate + barbell capacity available.</span>
												</div>
												<div class="space-y-1.5">
													<label for={`${idPrefix}-on-max-load`} class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">When Max Reached</label>
													<select
														id={`${idPrefix}-on-max-load`}
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof currentOnMax === 'string' && currentOnMax ? currentOnMax : 'expand_reps'}
														onchange={(event) => {
															const val = (event.currentTarget as HTMLSelectElement).value;
															updateBlockField(selectedBlock.client_id, onMaxKey, val);
														}}
													>
														<option value="expand_reps">Auto Rep Progression (Add reps at max load)</option>
														<option value="maintain">Maintain Load &amp; Reps (Hold steady)</option>
													</select>
													<span class="text-[10px] text-on-surface-variant/70 block leading-tight">Caps weight and auto-progresses target reps.</span>
												</div>
											</div>
										</details>
									</div>
								{/snippet}
								<div class="space-y-6">
									<div class="grid grid-cols-2 gap-3">
										<div class="space-y-2">
											<label for="superset-sets" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Sets</label>
											<input
												id="superset-sets"
												type="number"
												min="1"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.sets === 'number' ? selectedBlock.data.sets : 3}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'sets', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
										<div class="space-y-2">
											<label for="superset-rest" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Post-Superset Rest (s)</label>
											<input
												id="superset-rest"
												type="number"
												min="0"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.rest_seconds === 'number' ? selectedBlock.data.rest_seconds : 120}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'rest_seconds', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
									</div>

									<!-- Exercise A Section -->
									<div class="rounded-xl border border-primary/10 bg-primary/5 p-4 space-y-4">
										<p class="text-xs font-bold uppercase tracking-[0.18em] text-primary">Exercise A (First)</p>
										
										<div class="space-y-2">
											<label for="superset-a-name" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Exercise Name</label>
											<input
												id="superset-a-name"
												type="text"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.exercise_a_name === 'string' ? selectedBlock.data.exercise_a_name : ''}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'exercise_a_name', (event.currentTarget as HTMLInputElement).value)}
											/>
										</div>

										<div class="grid grid-cols-2 gap-3">
											<div class="space-y-2">
												<label for="superset-a-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Reps</label>
												<input
													id="superset-a-reps"
													type="text"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.reps_a === 'string' ? selectedBlock.data.reps_a : '5'}
													oninput={(event) => {
														const val = (event.currentTarget as HTMLInputElement).value;
														updateBlockField(selectedBlock.client_id, 'reps_a', val);
														const rangeMatch = val.match(/(\d+)\s*[-–]\s*(\d+)/);
														if (rangeMatch && selectedBlock.data.progression_type_a === 'double') {
															updateBlockField(selectedBlock.client_id, 'min_reps_a', Number(rangeMatch[1]));
															updateBlockField(selectedBlock.client_id, 'max_reps_a', Number(rangeMatch[2]));
														}
													}}
													placeholder="5 or 5-8"
												/>
											</div>
											<div class="space-y-2">
												<label for="superset-a-prog-type" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Progression</label>
												<select
													id="superset-a-prog-type"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.progression_type_a === 'string' ? selectedBlock.data.progression_type_a : 'none'}
													onchange={(event) => {
														const val = (event.currentTarget as HTMLSelectElement).value;
														updateBlockField(selectedBlock.client_id, 'progression_type_a', val);
														if (val === 'double') {
															let minR = selectedBlock.data.min_reps_a;
															let maxR = selectedBlock.data.max_reps_a;
															if (!minR || !maxR) {
																const rangeMatch = String(selectedBlock.data.reps_a || '').match(/(\d+)\s*[-–]\s*(\d+)/);
																if (rangeMatch) {
																	minR = Number(rangeMatch[1]);
																	maxR = Number(rangeMatch[2]);
																} else {
																	minR = 5;
																	maxR = 8;
																}
																updateBlockField(selectedBlock.client_id, 'min_reps_a', minR);
																updateBlockField(selectedBlock.client_id, 'max_reps_a', maxR);
															}
															if (!selectedBlock.data.increment_a) {
																updateBlockField(selectedBlock.client_id, 'increment_a', 2.5);
															}
														}
													}}
												>
													<option value="none">Standard / None</option>
													<option value="linear">Linear Progression (+kg each session)</option>
													<option value="double">Double Progression (Progress Reps ➔ Load)</option>
												</select>
											</div>
										</div>

										<div class="grid grid-cols-[1fr_110px] gap-3">
											<div class="space-y-2">
												<label for="superset-a-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Start Load</label>
												<input
													id="superset-a-load"
													type="number"
													step="0.5"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.start_load_a === 'number'
														? selectedBlock.data.start_load_a
														: (typeof selectedBlock.data.load_value_a === 'number'
															? selectedBlock.data.load_value_a
															: '')}
													oninput={(event) => {
														const val = Number((event.currentTarget as HTMLInputElement).value);
														updateBlockField(selectedBlock.client_id, 'start_load_a', val);
														if (!selectedBlock.data.load_unit_a) {
															updateBlockField(selectedBlock.client_id, 'load_unit_a', 'kg');
														}
													}}
													placeholder="0"
												/>
											</div>
											<div class="space-y-2">
												<label for="superset-a-unit" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Unit</label>
												<select
													id="superset-a-unit"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.load_unit_a === 'string' ? selectedBlock.data.load_unit_a : 'kg'}
													onchange={(event) => updateBlockField(selectedBlock.client_id, 'load_unit_a', (event.currentTarget as HTMLSelectElement).value)}
												>
													<option value="kg">kg</option>
													<option value="lb">lb</option>
												</select>
											</div>
										</div>

										{#if selectedBlock.data.progression_type_a === 'double'}
											<div class="rounded-lg border border-primary/20 bg-primary/10 p-3 space-y-3">
												<div class="flex items-center gap-1.5 text-primary text-xs font-bold uppercase tracking-wider">
													<span class="material-symbols-outlined text-sm">trending_up</span>
													<span>Double Progression</span>
												</div>
												<div class="grid grid-cols-3 gap-2">
													<div class="space-y-1">
														<label for="superset-a-min-reps" class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Min Reps</label>
														<input
															id="superset-a-min-reps"
															type="number"
															min="1"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.min_reps_a === 'number' ? selectedBlock.data.min_reps_a : 5}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'min_reps_a', Number((event.currentTarget as HTMLInputElement).value))}
														/>
													</div>
													<div class="space-y-1">
														<label for="superset-a-max-reps" class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Max Reps</label>
														<input
															id="superset-a-max-reps"
															type="number"
															min="1"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.max_reps_a === 'number' ? selectedBlock.data.max_reps_a : 8}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'max_reps_a', Number((event.currentTarget as HTMLInputElement).value))}
														/>
													</div>
													<div class="space-y-1">
														<label for="superset-a-inc-double" class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">+Load ({selectedBlock.data.load_unit_a || 'kg'})</label>
														<input
															id="superset-a-inc-double"
															type="number"
															step="0.5"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.increment_a === 'number' ? selectedBlock.data.increment_a : 2.5}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'increment_a', Number((event.currentTarget as HTMLInputElement).value))}
														/>
													</div>
												</div>
												<p class="text-[11px] text-on-surface-variant leading-relaxed">
													Progress from {selectedBlock.data.min_reps_a ?? 5} to {selectedBlock.data.max_reps_a ?? 8} reps with current weight. When all sets hit {selectedBlock.data.max_reps_a ?? 8} reps, load increases by +{selectedBlock.data.increment_a ?? 2.5}{selectedBlock.data.load_unit_a || 'kg'} and reps reset to {selectedBlock.data.min_reps_a ?? 5}.
												</p>
											</div>
										{/if}

										{#if selectedBlock.data.progression_type_a === 'linear'}
											<div class="grid grid-cols-2 gap-3 border-t border-primary/10 pt-3">
												<div class="space-y-2">
													<label for="superset-a-increment" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Increment ({selectedBlock.data.load_unit_a || 'kg'})</label>
													<input
														id="superset-a-increment"
														type="number"
														step="0.5"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.increment_a === 'number' ? selectedBlock.data.increment_a : 2.5}
														oninput={(event) => updateBlockField(selectedBlock.client_id, 'increment_a', Number((event.currentTarget as HTMLInputElement).value))}
													/>
												</div>
												<div class="space-y-2">
													<label for="superset-a-rule" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Rule</label>
													<select
														id="superset-a-rule"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.progression_rule_a === 'string' ? selectedBlock.data.progression_rule_a : 'add_each_session'}
														onchange={(event) => updateBlockField(selectedBlock.client_id, 'progression_rule_a', (event.currentTarget as HTMLSelectElement).value)}
													>
														<option value="add_each_session">Add each session</option>
														<option value="add_weekly">Add weekly</option>
														<option value="manual">Manual</option>
													</select>
												</div>
											</div>
										{/if}
										{@render supersetEquipmentCap('superset-a', 'max_load_a', 'on_max_load_a', selectedBlock.data.max_load_a, selectedBlock.data.on_max_load_a)}
									</div>

									<!-- Exercise B Section -->
									<div class="rounded-xl border border-secondary/10 bg-secondary/5 p-4 space-y-4">
										<p class="text-xs font-bold uppercase tracking-[0.18em] text-secondary">Exercise B (Second)</p>
										
										<div class="space-y-2">
											<label for="superset-b-name" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Exercise Name</label>
											<input
												id="superset-b-name"
												type="text"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.exercise_b_name === 'string' ? selectedBlock.data.exercise_b_name : ''}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'exercise_b_name', (event.currentTarget as HTMLInputElement).value)}
											/>
										</div>

										<div class="grid grid-cols-2 gap-3">
											<div class="space-y-2">
												<label for="superset-b-reps" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Reps</label>
												<input
													id="superset-b-reps"
													type="text"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.reps_b === 'string' ? selectedBlock.data.reps_b : '10'}
													oninput={(event) => {
														const val = (event.currentTarget as HTMLInputElement).value;
														updateBlockField(selectedBlock.client_id, 'reps_b', val);
														const rangeMatch = val.match(/(\d+)\s*[-–]\s*(\d+)/);
														if (rangeMatch && selectedBlock.data.progression_type_b === 'double') {
															updateBlockField(selectedBlock.client_id, 'min_reps_b', Number(rangeMatch[1]));
															updateBlockField(selectedBlock.client_id, 'max_reps_b', Number(rangeMatch[2]));
														}
													}}
													placeholder="10 or 5-8"
												/>
											</div>
											<div class="space-y-2">
												<label for="superset-b-prog-type" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Progression</label>
												<select
													id="superset-b-prog-type"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.progression_type_b === 'string' ? selectedBlock.data.progression_type_b : 'none'}
													onchange={(event) => {
														const val = (event.currentTarget as HTMLSelectElement).value;
														updateBlockField(selectedBlock.client_id, 'progression_type_b', val);
														if (val === 'double') {
															let minR = selectedBlock.data.min_reps_b;
															let maxR = selectedBlock.data.max_reps_b;
															if (!minR || !maxR) {
																const rangeMatch = String(selectedBlock.data.reps_b || '').match(/(\d+)\s*[-–]\s*(\d+)/);
																if (rangeMatch) {
																	minR = Number(rangeMatch[1]);
																	maxR = Number(rangeMatch[2]);
																} else {
																	minR = 5;
																	maxR = 8;
																}
																updateBlockField(selectedBlock.client_id, 'min_reps_b', minR);
																updateBlockField(selectedBlock.client_id, 'max_reps_b', maxR);
															}
															if (!selectedBlock.data.increment_b) {
																updateBlockField(selectedBlock.client_id, 'increment_b', 2.5);
															}
														}
													}}
												>
													<option value="none">Standard / None</option>
													<option value="linear">Linear Progression (+kg each session)</option>
													<option value="double">Double Progression (Progress Reps ➔ Load)</option>
												</select>
											</div>
										</div>

										<div class="grid grid-cols-[1fr_110px] gap-3">
											<div class="space-y-2">
												<label for="superset-b-load" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Start Load</label>
												<input
													id="superset-b-load"
													type="number"
													step="0.5"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.start_load_b === 'number'
														? selectedBlock.data.start_load_b
														: (typeof selectedBlock.data.load_value_b === 'number'
															? selectedBlock.data.load_value_b
															: '')}
													oninput={(event) => {
														const val = Number((event.currentTarget as HTMLInputElement).value);
														updateBlockField(selectedBlock.client_id, 'start_load_b', val);
														if (!selectedBlock.data.load_unit_b) {
															updateBlockField(selectedBlock.client_id, 'load_unit_b', 'kg');
														}
													}}
													placeholder="0"
												/>
											</div>
											<div class="space-y-2">
												<label for="superset-b-unit" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Unit</label>
												<select
													id="superset-b-unit"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.load_unit_b === 'string' ? selectedBlock.data.load_unit_b : 'kg'}
													onchange={(event) => updateBlockField(selectedBlock.client_id, 'load_unit_b', (event.currentTarget as HTMLSelectElement).value)}
												>
													<option value="kg">kg</option>
													<option value="lb">lb</option>
												</select>
											</div>
										</div>

										{#if selectedBlock.data.progression_type_b === 'double'}
											<div class="rounded-lg border border-secondary/20 bg-secondary/10 p-3 space-y-3">
												<div class="flex items-center gap-1.5 text-secondary text-xs font-bold uppercase tracking-wider">
													<span class="material-symbols-outlined text-sm">trending_up</span>
													<span>Double Progression</span>
												</div>
												<div class="grid grid-cols-3 gap-2">
													<div class="space-y-1">
														<label for="superset-b-min-reps" class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Min Reps</label>
														<input
															id="superset-b-min-reps"
															type="number"
															min="1"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.min_reps_b === 'number' ? selectedBlock.data.min_reps_b : 5}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'min_reps_b', Number((event.currentTarget as HTMLInputElement).value))}
														/>
													</div>
													<div class="space-y-1">
														<label for="superset-b-max-reps" class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Max Reps</label>
														<input
															id="superset-b-max-reps"
															type="number"
															min="1"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.max_reps_b === 'number' ? selectedBlock.data.max_reps_b : 8}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'max_reps_b', Number((event.currentTarget as HTMLInputElement).value))}
														/>
													</div>
													<div class="space-y-1">
														<label for="superset-b-inc-double" class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">+Load ({selectedBlock.data.load_unit_b || 'kg'})</label>
														<input
															id="superset-b-inc-double"
															type="number"
															step="0.5"
															class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-2 py-1.5 text-sm text-on-surface outline-none"
															value={typeof selectedBlock.data.increment_b === 'number' ? selectedBlock.data.increment_b : 2.5}
															oninput={(event) => updateBlockField(selectedBlock.client_id, 'increment_b', Number((event.currentTarget as HTMLInputElement).value))}
														/>
													</div>
												</div>
												<p class="text-[11px] text-on-surface-variant leading-relaxed">
													Progress from {selectedBlock.data.min_reps_b ?? 5} to {selectedBlock.data.max_reps_b ?? 8} reps with current weight. When all sets hit {selectedBlock.data.max_reps_b ?? 8} reps, load increases by +{selectedBlock.data.increment_b ?? 2.5}{selectedBlock.data.load_unit_b || 'kg'} and reps reset to {selectedBlock.data.min_reps_b ?? 5}.
												</p>
											</div>
										{/if}

										{#if selectedBlock.data.progression_type_b === 'linear'}
											<div class="grid grid-cols-2 gap-3 border-t border-secondary/10 pt-3">
												<div class="space-y-2">
													<label for="superset-b-increment" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Increment ({selectedBlock.data.load_unit_b || 'kg'})</label>
													<input
														id="superset-b-increment"
														type="number"
														step="0.5"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.increment_b === 'number' ? selectedBlock.data.increment_b : 2.5}
														oninput={(event) => updateBlockField(selectedBlock.client_id, 'increment_b', Number((event.currentTarget as HTMLInputElement).value))}
													/>
												</div>
												<div class="space-y-2">
													<label for="superset-b-rule" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Rule</label>
													<select
														id="superset-b-rule"
														class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
														value={typeof selectedBlock.data.progression_rule_b === 'string' ? selectedBlock.data.progression_rule_b : 'add_each_session'}
														onchange={(event) => updateBlockField(selectedBlock.client_id, 'progression_rule_b', (event.currentTarget as HTMLSelectElement).value)}
													>
														<option value="add_each_session">Add each session</option>
														<option value="add_weekly">Add weekly</option>
														<option value="manual">Manual</option>
													</select>
												</div>
											</div>
										{/if}
										{@render supersetEquipmentCap('superset-b', 'max_load_b', 'on_max_load_b', selectedBlock.data.max_load_b, selectedBlock.data.on_max_load_b)}
									</div>
								</div>
							{:else if selectedBlock.node_type_slug === 'deload'}
								<div class="space-y-4">
									<div class="rounded-xl border border-emerald-500/20 bg-emerald-500/5 p-3.5 flex items-center justify-between gap-3">
										<div>
											<p class="text-xs font-bold uppercase tracking-wider text-emerald-400">Deload Protocol</p>
											<p class="text-[11px] text-on-surface-variant">Scheduled fatigue dissipation & baseline recovery</p>
										</div>
										<span class="material-symbols-outlined text-emerald-400 text-xl">battery_charging_full</span>
									</div>

									<div class="space-y-2">
										<label for="deload-title" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Protocol Title</label>
										<input
											id="deload-title"
											type="text"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.title === 'string' ? selectedBlock.data.title : 'Deload & Recovery Protocol'}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'title', (event.currentTarget as HTMLInputElement).value)}
										/>
									</div>

									<div class="grid grid-cols-2 gap-3">
										<div class="space-y-2">
											<label for="deload-freq" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Trigger Every</label>
											<div class="flex items-center gap-1.5">
												<input
													id="deload-freq"
													type="number"
													min="1"
													max="16"
													class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
													value={typeof selectedBlock.data.frequency_weeks === 'number' ? selectedBlock.data.frequency_weeks : 4}
													oninput={(event) => updateBlockField(selectedBlock.client_id, 'frequency_weeks', Number((event.currentTarget as HTMLInputElement).value))}
												/>
												<span class="text-xs text-on-surface-variant font-medium">weeks</span>
											</div>
										</div>

										<div class="space-y-2">
											<label for="deload-rir" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Target RIR</label>
											<input
												id="deload-rir"
												type="number"
												min="1"
												max="5"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.target_rir === 'number' ? selectedBlock.data.target_rir : 3}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'target_rir', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
									</div>

									<div class="space-y-2">
										<label for="deload-strategy" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Recovery Strategy</label>
										<select
											id="deload-strategy"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.strategy === 'string' ? selectedBlock.data.strategy : 'volume'}
											onchange={(event) => updateBlockField(selectedBlock.client_id, 'strategy', (event.currentTarget as HTMLSelectElement).value)}
										>
											<option value="volume">Volume Reduction (Fewer sets, High RIR)</option>
											<option value="intensity">Intensity Reduction (15% Less Load)</option>
											<option value="hybrid">Hybrid (Reduced sets & load)</option>
										</select>
									</div>

									{#if selectedBlock.data.strategy === 'volume' || selectedBlock.data.strategy === 'hybrid'}
										<div class="space-y-2">
											<label for="deload-vol" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Volume Reduction (%)</label>
											<input
												id="deload-vol"
												type="number"
												min="10"
												max="75"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.volume_reduction_percent === 'number' ? selectedBlock.data.volume_reduction_percent : 40}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'volume_reduction_percent', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
									{/if}

									{#if selectedBlock.data.strategy === 'intensity' || selectedBlock.data.strategy === 'hybrid'}
										<div class="space-y-2">
											<label for="deload-int" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Load Reduction (%)</label>
											<input
												id="deload-int"
												type="number"
												min="5"
												max="50"
												class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
												value={typeof selectedBlock.data.intensity_reduction_percent === 'number' ? selectedBlock.data.intensity_reduction_percent : 15}
												oninput={(event) => updateBlockField(selectedBlock.client_id, 'intensity_reduction_percent', Number((event.currentTarget as HTMLInputElement).value))}
											/>
										</div>
									{/if}

									<!-- Manual Activation Toggle -->
									<div class="rounded-xl border border-outline-variant/20 bg-surface-container p-3 flex items-center justify-between gap-3">
										<div>
											<p class="text-xs font-semibold text-on-surface">Activate For Next Workout</p>
											<p class="text-[10px] text-on-surface-variant">Immediately activates deload mode in the player</p>
										</div>
										<label class="relative inline-flex items-center cursor-pointer">
											<input
												type="checkbox"
												class="sr-only peer"
												checked={Boolean(selectedBlock.data.is_active)}
												onchange={(event) => updateBlockField(selectedBlock.client_id, 'is_active', (event.currentTarget as HTMLInputElement).checked)}
											/>
											<div class="w-9 h-5 bg-surface-container-highest peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-emerald-500"></div>
										</label>
									</div>

									<div class="space-y-2">
										<label for="deload-notes" class="text-xs font-semibold uppercase tracking-[0.18em] text-on-surface-variant">Recovery Notes & Cues</label>
										<textarea
											id="deload-notes"
											rows="3"
											class="w-full rounded-md border border-outline-variant/20 bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none"
											value={typeof selectedBlock.data.notes === 'string' ? selectedBlock.data.notes : ''}
											oninput={(event) => updateBlockField(selectedBlock.client_id, 'notes', (event.currentTarget as HTMLTextAreaElement).value)}
											placeholder="Focus on clean form, speed, joint decompression, and high bar velocity..."
										></textarea>
									</div>
								</div>
							{/if}
						</div>

						<div class="border-t border-outline-variant/20 px-5 py-4">
							<div class="flex items-center justify-between gap-3">
								<button
									type="button"
									class="rounded-md border border-outline-variant/20 px-3 py-2 text-sm font-semibold text-on-surface transition-colors hover:bg-surface-container-high"
								>
									Advanced Settings
								</button>
								{#if selectedBlock.node_type_slug === 'section'}
									{@const currentGroup = blockGroups.find((g) => g.section?.client_id === selectedBlock.client_id)}
									<button
										type="button"
										class="inline-flex items-center gap-1.5 rounded-md bg-error-container px-3 py-2 text-sm font-semibold text-on-error-container transition-opacity hover:opacity-90 cursor-pointer"
										onclick={() => {
											if (currentGroup) {
												promptDeleteSection(currentGroup);
											} else {
												removeSelectedBlock();
											}
										}}
									>
										<span class="material-symbols-outlined text-base">delete</span>
										Delete {selectedBlock.data.kind === 'day' ? 'Day' : 'Section'}
									</button>
								{:else}
									<button
										type="button"
										class="rounded-md bg-error-container px-3 py-2 text-sm font-semibold text-on-error-container transition-opacity hover:opacity-90 cursor-pointer"
										onclick={removeSelectedBlock}
									>
										Remove
									</button>
								{/if}
							</div>
						</div>
					</div>
				{:else}
					<div class="flex h-full min-h-[240px] items-center justify-center px-8 text-center">
						<div>
							<p class="text-base font-semibold text-on-surface">Select a block</p>
							<p class="mt-2 text-sm text-on-surface-variant">The block properties panel slides in when a block is selected on the canvas.</p>
						</div>
					</div>
				{/if}
			</aside>
		</div>

		<AddBlockModal
			open={showAddBlock}
			{nodeTypes}
			placementLabel={addBlockPlacementLabel}
			onclose={closeAddBlockModal}
			onselect={addBlock}
		/>


		<AiArchitectModal
			open={showAiModal}
			mode="editor"
			onclose={() => (showAiModal = false)}
			onapply={handleAiApply}
		/>

		<RoutineJsonModal
			open={showJsonModal}
			mode="editor"
			initialTab={jsonModalInitialTab}
			workflow={workflow ? { id: workflow.id, name: title || workflow.name, description, is_public: isPublic } : undefined}
			{blocks}
			onclose={() => (showJsonModal = false)}
			onapply={handleJsonApply}
		/>

		{#if sectionToDelete}
			<div
				class="fixed inset-0 z-50 flex items-center justify-center bg-surface-lowest/80 p-4 backdrop-blur-sm"
				role="dialog"
				aria-modal="true"
				aria-labelledby="delete-section-title"
				tabindex="-1"
				onclick={(event) => {
					if (event.target === event.currentTarget) sectionToDelete = null;
				}}
				onkeydown={(event) => {
					if (event.key === 'Escape') sectionToDelete = null;
				}}
			>
				<div class="w-full max-w-md overflow-hidden rounded-xl border border-outline-variant/30 bg-surface-container p-6 shadow-2xl">
					<div class="flex items-start gap-4">
						<div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-error-container text-on-error-container">
							<span class="material-symbols-outlined text-2xl">delete_forever</span>
						</div>
						<div class="min-w-0 flex-1">
							<h3 id="delete-section-title" class="font-headline text-lg font-bold text-on-surface">
								Delete {sectionToDelete.kind === 'day' ? 'Day' : 'Section'}
							</h3>
							<p class="mt-1 text-sm font-semibold text-primary truncate">
								{sectionToDelete.title}
							</p>
							<p class="mt-2 text-xs leading-relaxed text-on-surface-variant">
								{#if sectionToDelete.blocks.length > 0}
									This section contains <span class="font-bold text-on-surface">{sectionToDelete.blocks.length} block(s)</span>. Do you want to delete the entire {sectionToDelete.kind === 'day' ? 'day' : 'section'} including all exercises, or only remove the section header?
								{:else}
									Are you sure you want to remove this empty {sectionToDelete.kind === 'day' ? 'day' : 'section'}?
								{/if}
							</p>
							<p class="mt-2 text-[11px] font-medium text-tertiary">
								💡 Tip: You can undo this change anytime with Ctrl+Z.
							</p>
						</div>
					</div>

					<div class="mt-6 flex flex-wrap items-center justify-end gap-2">
						<button
							type="button"
							class="rounded-lg border border-outline-variant/30 px-3.5 py-2 text-xs font-semibold uppercase tracking-wider text-on-surface transition-colors hover:bg-surface-container-high cursor-pointer"
							onclick={() => (sectionToDelete = null)}
						>
							Cancel
						</button>
						{#if sectionToDelete.blocks.length > 0}
							<button
								type="button"
								class="rounded-lg border border-outline-variant/30 px-3.5 py-2 text-xs font-semibold uppercase tracking-wider text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface cursor-pointer"
								title="Removes only the section divider, leaving exercises intact"
								onclick={() => deleteSectionGroup(sectionToDelete!, false)}
							>
								Header Only
							</button>
						{/if}
						<button
							type="button"
							class="inline-flex items-center gap-1.5 rounded-lg bg-error px-3.5 py-2 text-xs font-semibold uppercase tracking-wider text-on-error transition-opacity hover:opacity-90 shadow-sm cursor-pointer"
							onclick={() => deleteSectionGroup(sectionToDelete!, true)}
						>
							<span class="material-symbols-outlined text-sm">delete</span>
							{sectionToDelete.blocks.length > 0 ? `Delete All (${sectionToDelete.blocks.length + 1})` : 'Delete Section'}
						</button>
					</div>
				</div>
			</div>
		{/if}
	</div>
{/if}
