<script lang="ts">
	import { tick } from 'svelte';
	import {
		EXERCISE_CATALOG,
		CUSTOM_EXERCISE_VALUE,
		findCatalogExerciseBySlug,
		resolveExerciseSelectValue,
		type ExerciseCatalogItem
	} from './exercises';

	interface Props {
		label: string;
		exerciseName: string;
		exerciseSlug?: string;
		isTimed?: boolean;
		onSelect: (next: { name: string; slug: string; defaultDuration?: number }) => void;
		onOpenDemo?: (name: string, slug: string) => void;
	}

	let { label, exerciseName, exerciseSlug, isTimed = false, onSelect, onOpenDemo }: Props = $props();

	let open = $state(false);
	let search = $state('');
	let equipmentFilter = $state<'all' | ExerciseCatalogItem['equipment']>('all');
	let activeIndex = $state(0);
	let containerEl = $state<HTMLDivElement | null>(null);
	let triggerEl = $state<HTMLButtonElement | null>(null);
	let inputEl = $state<HTMLInputElement | null>(null);
	let listEl = $state<HTMLDivElement | null>(null);

	const selectVal = $derived(resolveExerciseSelectValue(exerciseName, exerciseSlug));
	const catalogEntry = $derived(
		selectVal && selectVal !== CUSTOM_EXERCISE_VALUE ? findCatalogExerciseBySlug(selectVal) : undefined
	);

	const filteredItems = $derived.by(() => {
		const q = search.trim().toLowerCase();
		return EXERCISE_CATALOG.filter((item) => {
			if (equipmentFilter !== 'all' && item.equipment !== equipmentFilter) return false;
			if (!q) return true;
			return (
				item.name.toLowerCase().includes(q) ||
				item.slug.toLowerCase().includes(q) ||
				item.category.toLowerCase().includes(q) ||
				item.equipment.toLowerCase().includes(q)
			);
		});
	});

	const trimmedSearch = $derived(search.trim());
	const hasExactCatalogMatch = $derived(
		trimmedSearch.length > 0 &&
			EXERCISE_CATALOG.some((i) => i.name.toLowerCase() === trimmedSearch.toLowerCase())
	);

	async function openDropdown() {
		open = true;
		search = exerciseName;
		activeIndex = 0;
		await tick();
		inputEl?.focus();
		inputEl?.select();
	}

	async function closeDropdown(restoreFocus = false) {
		open = false;
		if (restoreFocus) {
			await tick();
			triggerEl?.focus();
		}
	}

	function pickCatalogItem(item: ExerciseCatalogItem) {
		onSelect({
			name: item.name,
			slug: item.slug,
			defaultDuration: isTimed ? item.defaultDuration : undefined
		});
		void closeDropdown(true);
	}

	function pickCustomName(name: string) {
		const clean = name.trim();
		if (!clean) return;
		onSelect({ name: clean, slug: 'custom' });
		void closeDropdown(true);
	}

	function clearSelection() {
		onSelect({ name: '', slug: '' });
		search = '';
		open = false;
	}

	function scrollActiveIntoView(idx: number) {
		requestAnimationFrame(() => {
			listEl?.querySelector<HTMLElement>(`[data-ex-idx="${idx}"]`)?.scrollIntoView({ block: 'nearest' });
		});
	}

	function handleWindowPointerDown(e: PointerEvent) {
		if (!open) return;
		const target = e.target as Node | null;
		if (target && containerEl?.contains(target)) return;
		open = false;
	}

	function handleFocusOut(e: FocusEvent) {
		if (!open) return;
		const next = e.relatedTarget as Node | null;
		if (!next || containerEl?.contains(next)) return;
		open = false;
	}

	const equipmentTabs: Array<{ id: 'all' | ExerciseCatalogItem['equipment']; label: string }> = [
		{ id: 'all', label: 'All' },
		{ id: 'barbell', label: 'Barbell' },
		{ id: 'dumbbell', label: 'DB' },
		{ id: 'rings', label: 'Rings' },
		{ id: 'bodyweight', label: 'BW' },
		{ id: 'machine', label: 'Mach' }
	];
</script>

<svelte:window onpointerdown={handleWindowPointerDown} />

<div bind:this={containerEl} class="space-y-1.5 relative" onfocusout={handleFocusOut}>
	<span class="text-on-surface-variant block font-medium">{label}</span>

	{#if !open}
		<div class="flex items-center gap-1.5">
			<button
				bind:this={triggerEl}
				type="button"
				class="flex-1 min-w-0 text-left bg-surface-container-high border border-outline-variant/30 hover:border-primary/50 rounded-xl px-3 py-2 text-xs font-semibold flex items-center justify-between gap-2 transition-colors"
				onclick={openDropdown}
			>
				<span class="truncate {exerciseName ? 'text-on-surface' : 'text-on-surface-variant/60 italic'}">
					{exerciseName || 'Search exercise or type custom...'}
				</span>
				<span class="material-symbols-outlined text-sm text-on-surface-variant shrink-0">search</span>
			</button>
			{#if exerciseName}
				<button
					type="button"
					class="p-2 rounded-xl bg-surface-container-high border border-outline-variant/30 text-on-surface-variant hover:text-error transition-colors"
					title="Clear exercise"
					onclick={clearSelection}
				>
					<span class="material-symbols-outlined text-sm leading-none">close</span>
				</button>
			{/if}
		</div>
	{:else}
		<div class="rounded-2xl bg-surface-container-low border border-primary/50 shadow-2xl overflow-hidden">
			<div class="px-2.5 py-2 border-b border-outline-variant/20 bg-surface-container flex items-center gap-1.5">
				<span class="material-symbols-outlined text-sm text-primary">search</span>
				<input
					bind:this={inputEl}
					bind:value={search}
					oninput={() => (activeIndex = 0)}
					onkeydown={(e) => {
						const total = filteredItems.length + (trimmedSearch && !hasExactCatalogMatch ? 1 : 0);
						if (e.key === 'Escape') {
							e.preventDefault();
							void closeDropdown(true);
						} else if (e.key === 'ArrowDown') {
							e.preventDefault();
							if (total > 0) {
								activeIndex = (activeIndex + 1) % total;
								scrollActiveIntoView(activeIndex);
							}
						} else if (e.key === 'ArrowUp') {
							e.preventDefault();
							if (total > 0) {
								activeIndex = (activeIndex - 1 + total) % total;
								scrollActiveIntoView(activeIndex);
							}
						} else if (e.key === 'Enter') {
							e.preventDefault();
							if (activeIndex < filteredItems.length) {
								pickCatalogItem(filteredItems[activeIndex]);
							} else if (trimmedSearch) {
								pickCustomName(trimmedSearch);
							}
						}
					}}
					placeholder="Filter by name, muscle, barbell..."
					class="flex-1 bg-transparent text-xs text-on-surface placeholder:text-on-surface-variant/60 focus:outline-none"
				/>
				<button
					type="button"
					class="text-xs text-on-surface-variant hover:text-on-surface px-1"
					onclick={() => void closeDropdown(true)}
				>
					✕
				</button>
			</div>

			<div class="px-2 py-1 border-b border-outline-variant/15 flex flex-wrap gap-1 bg-surface-container/60">
				{#each equipmentTabs as tab (tab.id)}
					<button
						type="button"
						class="px-1.5 py-0.5 rounded-md text-[10px] font-bold transition-colors {equipmentFilter === tab.id ? 'bg-primary/20 text-primary border border-primary/40' : 'text-on-surface-variant hover:bg-surface-container-high border border-transparent'}"
						onclick={() => {
							equipmentFilter = tab.id;
							activeIndex = 0;
							inputEl?.focus();
						}}
					>
						{tab.label}
					</button>
				{/each}
			</div>

			<div bind:this={listEl} class="max-h-52 overflow-y-auto overscroll-contain p-1 space-y-0.5">
				{#each filteredItems as item, idx (item.slug)}
					<button
						type="button"
						data-ex-idx={idx}
						class="w-full text-left px-2 py-1.5 rounded-xl flex items-center justify-between gap-2 text-xs transition-colors {activeIndex === idx ? 'bg-primary/15 text-on-surface border border-primary/35' : 'hover:bg-surface-container-high text-on-surface border border-transparent'}"
						onmouseenter={() => (activeIndex = idx)}
						onclick={() => pickCatalogItem(item)}
					>
						<div class="min-w-0 flex-1">
							<div class="font-semibold truncate">{item.name}</div>
							<div class="text-[10px] text-on-surface-variant truncate">{item.category}</div>
						</div>
						<span class="text-[9px] uppercase font-bold px-1.5 py-0.5 rounded bg-surface-container-highest text-on-surface-variant shrink-0">
							{item.equipment}
						</span>
					</button>
				{/each}

				{#if trimmedSearch && !hasExactCatalogMatch}
					{@const customIdx = filteredItems.length}
					<button
						type="button"
						data-ex-idx={customIdx}
						class="w-full text-left px-2 py-2 rounded-xl flex items-center gap-2 text-xs font-semibold transition-colors {activeIndex === customIdx ? 'bg-secondary/20 text-secondary border border-secondary/40' : 'hover:bg-surface-container-high text-secondary border border-transparent'}"
						onmouseenter={() => (activeIndex = customIdx)}
						onclick={() => pickCustomName(trimmedSearch)}
					>
						<span class="material-symbols-outlined text-sm shrink-0">edit_note</span>
						<span class="truncate">Use custom: "{trimmedSearch}"</span>
					</button>
				{/if}

				{#if filteredItems.length === 0 && !trimmedSearch}
					<div class="px-3 py-4 text-center text-[11px] text-on-surface-variant">
						No exercises match this filter
					</div>
				{/if}
			</div>
		</div>
	{/if}

	{#if selectVal === CUSTOM_EXERCISE_VALUE && exerciseName.trim()}
		<div class="flex items-center justify-between gap-2 text-[10px] text-on-surface-variant/80 px-1">
			<span class="uppercase tracking-wider text-secondary font-bold">Custom exercise</span>
			{#if onOpenDemo}
				<button
					type="button"
					class="inline-flex items-center gap-1 rounded-lg border border-outline-variant/30 bg-surface-container-high px-2 py-0.5 text-[10px] font-semibold text-primary hover:border-primary/40 cursor-pointer"
					onclick={() => onOpenDemo(exerciseName, 'custom')}
				>
					<span class="material-symbols-outlined text-xs">accessibility_new</span>
					<span>Preview / YouTube</span>
				</button>
			{/if}
		</div>
	{:else if catalogEntry}
		<div class="flex items-center justify-between gap-2 text-[10px] text-on-surface-variant/80 px-1">
			<div class="flex items-center gap-1.5 min-w-0 truncate">
				<span class="uppercase tracking-wider">{catalogEntry.equipment}</span>
				<span class="font-mono text-primary/80 truncate">• {catalogEntry.slug}</span>
			</div>
			{#if onOpenDemo}
				<button
					type="button"
					class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-primary/30 bg-primary/10 px-2 py-0.5 text-[10px] font-bold text-primary hover:bg-primary/20 cursor-pointer"
					onclick={() => onOpenDemo(catalogEntry.name, catalogEntry.slug)}
				>
					<span class="material-symbols-outlined text-xs">accessibility_new</span>
					<span>Demo</span>
				</button>
			{/if}
		</div>
	{/if}
</div>
