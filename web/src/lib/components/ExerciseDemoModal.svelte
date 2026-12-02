<script lang="ts">
	import { browser } from '$app/environment';
	import { formatMuscleLabel, resolveExerciseDemo } from '$lib/graph/exerciseDemos';
	import {
		DIFFICULTY_LABELS_PT,
		EXERCISE_DEMO_PT,
		FRAME_LABELS_PT,
		formatMuscleLabelPt
	} from '$lib/graph/exerciseDemosPt';

	interface Props {
		open: boolean;
		exerciseName?: string;
		exerciseSlug?: string;
		onclose: () => void;
	}

	const DEMO_LANG_KEY = 'repengine:demo-lang';

	const { open, exerciseName = '', exerciseSlug = '', onclose }: Props = $props();

	let flipbookMode = $state(false);
	let activeFrameIndex = $state(0);
	let lang = $state<'pt' | 'en'>(
		browser && localStorage.getItem(DEMO_LANG_KEY) === 'en' ? 'en' : 'pt'
	);

	const resolved = $derived(resolveExerciseDemo(exerciseSlug, exerciseName));
	const ptData = $derived(resolved.demo ? EXERCISE_DEMO_PT[resolved.slug] : undefined);
	const isPt = $derived(lang === 'pt');

	const activeSubtitle = $derived.by(() => {
		if (!resolved.demo) return isPt ? 'Exercício personalizado' : 'Custom exercise';
		const nameLabel = isPt && ptData ? ptData.namePt : resolved.demo.repdbName;
		const diff = resolved.demo.difficulty
			? isPt
				? (DIFFICULTY_LABELS_PT[resolved.demo.difficulty] ?? resolved.demo.difficulty)
				: resolved.demo.difficulty
			: '';
		return diff ? `${nameLabel} • ${diff}` : nameLabel;
	});

	const activeInstructions = $derived(
		isPt && ptData?.instructionsPt.length ? ptData.instructionsPt : (resolved.demo?.instructions ?? [])
	);
	const activeTips = $derived(
		isPt && ptData?.tipsPt.length ? ptData.tipsPt : (resolved.demo?.tips ?? [])
	);

	function setLang(next: 'pt' | 'en') {
		lang = next;
		if (browser) {
			try {
				localStorage.setItem(DEMO_LANG_KEY, next);
			} catch {
				// Ignore storage errors in restricted contexts
			}
		}
	}

	function frameLabel(label: string): string {
		return isPt ? (FRAME_LABELS_PT[label] ?? label) : label;
	}

	function muscleLabel(muscle: string): string {
		return isPt ? formatMuscleLabelPt(muscle) : formatMuscleLabel(muscle);
	}

	$effect(() => {
		if (!open) {
			flipbookMode = false;
			activeFrameIndex = 0;
			return;
		}
		activeFrameIndex = 0;
	});

	$effect(() => {
		const frameCount = resolved.demo?.images.length ?? 0;
		if (!open || !flipbookMode || frameCount <= 1) return;

		const timer = setInterval(() => {
			activeFrameIndex = (activeFrameIndex + 1) % frameCount;
		}, 950);

		return () => clearInterval(timer);
	});

	function handleKeydown(event: KeyboardEvent) {
		if (open && event.key === 'Escape') {
			onclose();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-3 sm:p-4 backdrop-blur-md"
		role="presentation"
		onclick={(e) => {
			if (e.target === e.currentTarget) onclose();
		}}
	>
		<div
			class="relative max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl border border-white/10 bg-surface-container p-4 sm:p-6 shadow-2xl custom-scrollbar"
			role="dialog"
			aria-modal="true"
			aria-labelledby="exercise-demo-title"
		>
			<div class="mb-4 flex items-start justify-between gap-2">
				<div class="flex min-w-0 items-start gap-3">
					<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary/15 text-primary border border-primary/25">
						<span class="material-symbols-outlined text-2xl">accessibility_new</span>
					</div>
					<div class="min-w-0">
						<h3 id="exercise-demo-title" class="font-headline text-lg sm:text-xl font-bold text-on-surface leading-tight break-words">
							{resolved.displayName}
						</h3>
						<p class="mt-0.5 text-xs text-on-surface-variant">
							{activeSubtitle}
						</p>
					</div>
				</div>

				<div class="flex shrink-0 items-center gap-1.5">
					{#if resolved.demo}
						<div class="inline-flex rounded-lg border border-white/10 bg-surface-container-lowest p-0.5 text-[10px] font-bold">
							<button
								type="button"
								class={`rounded-md px-2 py-1 transition-colors cursor-pointer ${
									lang === 'pt' ? 'bg-primary text-on-primary-fixed' : 'text-on-surface-variant hover:text-on-surface'
								}`}
								onclick={() => setLang('pt')}
							>
								PT
							</button>
							<button
								type="button"
								class={`rounded-md px-2 py-1 transition-colors cursor-pointer ${
									lang === 'en' ? 'bg-primary text-on-primary-fixed' : 'text-on-surface-variant hover:text-on-surface'
								}`}
								onclick={() => setLang('en')}
							>
								EN
							</button>
						</div>
					{/if}
					<button
						type="button"
						class="flex h-8 w-8 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface cursor-pointer"
						onclick={onclose}
						aria-label="Close modal"
					>
						<span class="material-symbols-outlined text-lg">close</span>
					</button>
				</div>
			</div>

			{#if resolved.demo}
				<!-- Visual Illustrations -->
				<div class="mb-4 space-y-2.5">
					{#if resolved.demo.images.length > 1}
						<div class="flex items-center justify-between gap-2">
							<span class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">
								{isPt ? 'Demonstração de Execução' : 'Form Demonstration'}
							</span>
							<button
								type="button"
								class={`inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer ${
									flipbookMode
										? 'border-primary/40 bg-primary/15 text-primary'
										: 'border-white/10 bg-surface-container-lowest text-on-surface-variant hover:text-on-surface'
								}`}
								onclick={() => {
									flipbookMode = !flipbookMode;
									activeFrameIndex = 0;
								}}
							>
								<span class="material-symbols-outlined text-sm">
									{flipbookMode ? 'pause_circle' : 'play_circle'}
								</span>
								<span>
									{flipbookMode
										? (isPt ? 'Pausar Loop' : 'Pause Loop')
										: (isPt ? 'Animar Loop' : 'Animate Loop')}
								</span>
							</button>
						</div>
					{/if}

					{#if flipbookMode && resolved.demo.images.length > 1}
						{@const frame = resolved.demo.images[activeFrameIndex] ?? resolved.demo.images[0]}
						<div class="mx-auto max-w-sm rounded-xl border border-white/10 bg-white p-3">
							<div class="mb-1.5 flex items-center justify-between">
								<span class="rounded-md bg-slate-900/10 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-slate-700">
									{frameLabel(frame.label)}
								</span>
								<span class="text-[10px] font-semibold text-slate-500">
									{activeFrameIndex + 1} / {resolved.demo.images.length}
								</span>
							</div>
							<img
								src={frame.src}
								alt={`${resolved.displayName} — ${frameLabel(frame.label)}`}
								class="mx-auto aspect-square w-full max-w-[300px] object-contain"
							/>
						</div>
					{:else}
						<div class={`grid gap-3 ${resolved.demo.images.length > 1 ? 'grid-cols-2' : 'grid-cols-1 max-w-xs mx-auto'}`}>
							{#each resolved.demo.images as frame}
								<div class="rounded-xl border border-white/10 bg-white p-2.5">
									<div class="mb-1 flex items-center justify-between">
										<span class="rounded-md bg-slate-900/10 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-slate-700">
											{frameLabel(frame.label)}
										</span>
									</div>
									<img
										src={frame.src}
										alt={`${resolved.displayName} — ${frameLabel(frame.label)}`}
										class="mx-auto aspect-square w-full object-contain"
										loading="lazy"
									/>
								</div>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Target Muscles -->
				{#if resolved.demo.primaryMuscles.length > 0 || resolved.demo.secondaryMuscles.length > 0}
					<div class="mb-4 flex flex-wrap items-center gap-1.5">
						{#each resolved.demo.primaryMuscles as muscle}
							<span class="rounded-full border border-primary/30 bg-primary/10 px-2.5 py-0.5 text-[10px] font-bold text-primary">
								{muscleLabel(muscle)}
							</span>
						{/each}
						{#each resolved.demo.secondaryMuscles as muscle}
							<span class="rounded-full border border-white/10 bg-surface-container-lowest px-2.5 py-0.5 text-[10px] font-semibold text-on-surface-variant">
								{muscleLabel(muscle)}
							</span>
						{/each}
					</div>
				{/if}

				<!-- Instructions -->
				{#if activeInstructions.length > 0}
					<div class="mb-4 rounded-xl border border-white/5 bg-surface-container-lowest/80 p-3.5">
						<h4 class="mb-2 text-[11px] font-bold uppercase tracking-wider text-on-surface-variant">
							{isPt ? 'Passo a passo' : 'Execution Steps'}
						</h4>
						<ol class="space-y-1.5 text-xs text-on-surface/90 leading-relaxed">
							{#each activeInstructions as step, idx}
								<li class="flex gap-2">
									<span class="font-bold text-primary shrink-0">{idx + 1}.</span>
									<span>{step}</span>
								</li>
							{/each}
						</ol>
					</div>
				{/if}

				<!-- Tips -->
				{#if activeTips.length > 0}
					<div class="mb-4 rounded-xl border border-secondary/20 bg-secondary/5 p-3.5">
						<h4 class="mb-1.5 flex items-center gap-1.5 text-[11px] font-bold uppercase tracking-wider text-secondary">
							<span class="material-symbols-outlined text-sm">tips_and_updates</span>
							<span>{isPt ? 'Dicas de Técnica' : 'Form Cues'}</span>
						</h4>
						<ul class="space-y-1 text-xs text-on-surface/90 leading-relaxed">
							{#each activeTips as tip}
								<li class="flex gap-2">
									<span class="text-secondary shrink-0">•</span>
									<span>{tip}</span>
								</li>
							{/each}
						</ul>
					</div>
				{/if}
			{:else}
				<div class="mb-4 rounded-xl border border-white/10 bg-surface-container-lowest p-5 text-center">
					<span class="material-symbols-outlined text-3xl text-on-surface-variant">fitness_center</span>
					<p class="mt-2 text-sm font-semibold text-on-surface">
						{isPt ? 'Sem ilustração interna para este exercício personalizado.' : 'No built-in illustration for this custom movement.'}
					</p>
					<p class="mt-1 text-xs text-on-surface-variant">
						{isPt
							? `Busque vídeos de execução rápida no YouTube para "${resolved.displayName}".`
							: `Open a quick YouTube search to check technique videos for "${resolved.displayName}".`}
					</p>
				</div>
			{/if}

			<!-- Footer: Attribution & YouTube fallback/video lookup -->
			<div class="flex flex-wrap items-center justify-between gap-3 border-t border-white/10 pt-3">
				<p class="text-[11px] text-on-surface-variant">
					{#if resolved.demo}
						{isPt ? 'Dados de exercício por' : 'Exercise data by'}
						<a
							href="https://repdb.co"
							target="_blank"
							rel="noopener noreferrer"
							class="font-semibold text-primary hover:underline"
						>
							RepDB (repdb.co)
						</a>
					{:else}
						{isPt ? 'Busca rápida de técnica' : 'Custom exercise lookup'}
					{/if}
				</p>

				<a
					href={resolved.youtubeSearchUrl}
					target="_blank"
					rel="noopener noreferrer"
					class="inline-flex items-center gap-1.5 rounded-xl border border-white/15 bg-surface-container-high px-3 py-1.5 text-xs font-bold text-on-surface transition-colors hover:border-primary/40 hover:text-primary"
				>
					<span class="material-symbols-outlined text-base text-rose-400">smart_display</span>
					<span>{isPt ? 'Ver no YouTube' : 'Watch on YouTube'}</span>
				</a>
			</div>
		</div>
	</div>
{/if}
