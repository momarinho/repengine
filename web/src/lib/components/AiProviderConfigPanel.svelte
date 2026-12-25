<script lang="ts">
	import {
		AI_PROVIDERS,
		detectProviderFromKey,
		getProviderMeta,
		isAiProvider,
		type AiProvider,
		type AiProviderSelection
	} from '$lib/ai/providers';

	type ModelOption = {
		id: string;
		name: string;
		provider?: AiProvider;
		isVision?: boolean;
	};

	type Props = {
		open: boolean;
		provider?: AiProviderSelection;
		apiKey?: string;
		selectedModel?: string;
		visionOnly?: boolean;
		disabled?: boolean;
		onResolvedProvider?: (provider: AiProvider) => void;
	};

	let {
		open,
		provider = $bindable<AiProviderSelection>('auto'),
		apiKey = $bindable(''),
		selectedModel = $bindable('auto'),
		visionOnly = false,
		disabled = false,
		onResolvedProvider
	}: Props = $props();

	let showKeySecret = $state(false);
	let availableModels = $state<ModelOption[]>([]);
	let serverProviders = $state<AiProvider[]>([]);
	let resolvedFromServer = $state<AiProvider | null>(null);
	let isLoadingModels = $state(false);
	let hasHydratedStorage = $state(false);

	$effect(() => {
		if (typeof window === 'undefined' || hasHydratedStorage) return;
		hasHydratedStorage = true;

		const savedProvider = localStorage.getItem('repengine_ai_provider');
		if (savedProvider === 'auto' || isAiProvider(savedProvider)) {
			provider = savedProvider;
		}

		const savedKey =
			localStorage.getItem('repengine_ai_api_key') ||
			localStorage.getItem('repengine_gemini_api_key') ||
			localStorage.getItem('repengine_openai_api_key') ||
			'';
		if (savedKey) {
			apiKey = savedKey;
		}

		const savedModel = localStorage.getItem('repengine_ai_selected_model');
		if (savedModel) {
			selectedModel = savedModel;
		}
	});

	const effectiveProvider = $derived.by<AiProvider>(() => {
		if (provider !== 'auto') return provider;
		const fromKey = detectProviderFromKey(apiKey);
		if (fromKey) return fromKey;
		if (resolvedFromServer) return resolvedFromServer;
		if (serverProviders.length > 0) return serverProviders[0];
		return 'gemini';
	});

	const activeMeta = $derived(getProviderMeta(effectiveProvider));

	$effect(() => {
		onResolvedProvider?.(effectiveProvider);
	});

	function handleProviderChange(next: string): void {
		const valid: AiProviderSelection = next === 'auto' || isAiProvider(next) ? next : 'auto';
		provider = valid;
		selectedModel = 'auto';
		if (typeof window !== 'undefined') {
			localStorage.setItem('repengine_ai_provider', valid);
			localStorage.removeItem('repengine_ai_selected_model');
		}
	}

	function handleApiKeyInput(next: string): void {
		apiKey = next;
		if (typeof window !== 'undefined') {
			const clean = next.trim();
			if (clean) {
				localStorage.setItem('repengine_ai_api_key', clean);
				localStorage.setItem('repengine_gemini_api_key', clean);
			} else {
				localStorage.removeItem('repengine_ai_api_key');
				localStorage.removeItem('repengine_gemini_api_key');
				localStorage.removeItem('repengine_openai_api_key');
			}
		}
	}

	function handleModelChange(next: string): void {
		selectedModel = next;
		if (typeof window !== 'undefined') {
			if (next && next !== 'auto') {
				localStorage.setItem('repengine_ai_selected_model', next);
			} else {
				localStorage.removeItem('repengine_ai_selected_model');
			}
		}
	}

	async function loadModels(key: string, prov: AiProviderSelection): Promise<void> {
		if (typeof window === 'undefined') return;
		isLoadingModels = true;
		try {
			const res = await fetch('/api/ai/models', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					...(key.trim() ? { 'x-ai-api-key': key.trim() } : {}),
					...(prov !== 'auto' ? { 'x-ai-provider': prov } : {})
				},
				body: JSON.stringify({
					apiKey: key.trim(),
					provider: prov
				})
			});
			if (res.ok) {
				const data = await res.json();
				if (Array.isArray(data?.models)) {
					availableModels = data.models;
				}
				if (Array.isArray(data?.serverProviders)) {
					serverProviders = data.serverProviders;
				}
				if (isAiProvider(data?.provider)) {
					resolvedFromServer = data.provider;
				}
			}
		} catch (e) {
			console.error('Failed to load AI models', e);
		} finally {
			isLoadingModels = false;
		}
	}

	let debounceTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		const isOpen = open;
		const key = apiKey;
		const prov = provider;
		clearTimeout(debounceTimer);
		if (isOpen) {
			debounceTimer = setTimeout(() => {
				loadModels(key, prov);
			}, 300);
		}
		return () => clearTimeout(debounceTimer);
	});

	function serverEnvStatusLabel(id: AiProvider): string {
		if (id !== 'ollama' && id !== 'custom') return '';
		return serverProviders.includes(id) ? ' (Configured on server)' : ' (Set env var on server)';
	}

	const isServerEnvMissing = $derived(
		activeMeta.serverOnlyBaseUrl && !serverProviders.includes(activeMeta.id)
	);
</script>

<div class="space-y-3">
	<!-- Provider selector -->
	<div class="space-y-1">
		<div class="flex items-center justify-between">
			<label for="ai-provider-select" class="text-[11px] font-semibold text-on-surface-variant flex items-center gap-1.5">
				<span class="material-symbols-outlined text-sm text-primary">hub</span>
				AI Provider:
			</label>
			{#if activeMeta.docsUrl}
				<a
					href={activeMeta.docsUrl}
					target="_blank"
					rel="noopener noreferrer"
					class="text-[11px] font-medium text-primary hover:underline inline-flex items-center gap-1"
				>
					Get API Key
					<span class="material-symbols-outlined text-[13px]">open_in_new</span>
				</a>
			{/if}
		</div>
		<select
			id="ai-provider-select"
			class="w-full rounded-lg border border-outline-variant/30 bg-surface-container px-3 py-2 text-xs text-on-surface focus:border-primary focus:outline-none"
			value={provider}
			onchange={(e) => handleProviderChange((e.currentTarget as HTMLSelectElement).value)}
			{disabled}
		>
			<option value="auto">Auto-detect from key ({activeMeta.shortLabel})</option>
			{#each AI_PROVIDERS as item}
				<option value={item.id}>
					{item.label}{serverEnvStatusLabel(item.id)}
				</option>
			{/each}
		</select>
		<p class="text-[10px] text-on-surface-variant/85">
			{activeMeta.hint}
		</p>
	</div>

	{#if isServerEnvMissing}
		<div class="rounded-lg border border-warning/30 bg-warning/10 px-3 py-2 text-[11px] text-warning flex items-start gap-2">
			<span class="material-symbols-outlined text-sm shrink-0 mt-0.5">warning</span>
			<span>
				{#if activeMeta.id === 'ollama'}
					Set <code>OLLAMA_BASE_URL</code> in the server <code>.env</code> to enable Ollama safely.
				{:else}
					Set <code>AI_CUSTOM_BASE_URL</code> in the server <code>.env</code> to enable a custom OpenAI-compatible endpoint.
				{/if}
			</span>
		</div>
	{/if}

	<!-- API key input -->
	<div class="space-y-1">
		<label for="ai-byok-key-input" class="text-[11px] font-semibold text-on-surface-variant block">
			{activeMeta.requiresKey ? `${activeMeta.shortLabel} API Key:` : `${activeMeta.shortLabel} API Key (Optional):`}
		</label>
		<div class="relative">
			<input
				id="ai-byok-key-input"
				type={showKeySecret ? 'text' : 'password'}
				class="w-full rounded-lg border border-outline-variant/30 bg-surface-container px-3 py-2 pr-9 text-xs text-on-surface placeholder:text-on-surface-variant/50 focus:border-primary focus:outline-none font-mono"
				placeholder={activeMeta.placeholder}
				value={apiKey}
				oninput={(e) => handleApiKeyInput((e.currentTarget as HTMLInputElement).value)}
				{disabled}
			/>
			<button
				type="button"
				class="absolute right-2.5 top-1/2 -translate-y-1/2 text-on-surface-variant hover:text-on-surface"
				onclick={() => (showKeySecret = !showKeySecret)}
				title={showKeySecret ? 'Hide key' : 'Show key'}
			>
				<span class="material-symbols-outlined text-base">
					{showKeySecret ? 'visibility_off' : 'visibility'}
				</span>
			</button>
		</div>
		<p class="text-[10px] text-on-surface-variant/80">
			Saved only locally in your browser. Leave blank if configured in the server <code>.env</code>.
		</p>
	</div>

	{#if visionOnly && !activeMeta.supportsVision}
		<div class="rounded-lg border border-warning/30 bg-warning/10 px-3 py-2 text-[11px] text-warning flex items-start gap-2">
			<span class="material-symbols-outlined text-sm shrink-0 mt-0.5">visibility_off</span>
			<span>{activeMeta.label} does not support image scanning. Use text input or pick another provider.</span>
		</div>
	{/if}

	<!-- Model selector -->
	<div class="pt-2 border-t border-outline-variant/15 space-y-1.5">
		<div class="flex items-center justify-between">
			<label for="ai-byok-model-select" class="text-[11px] font-semibold text-on-surface-variant flex items-center gap-1.5">
				<span class="material-symbols-outlined text-sm text-primary">tune</span>
				Model:
			</label>
			{#if isLoadingModels}
				<span class="text-[10px] text-primary flex items-center gap-1">
					<span class="material-symbols-outlined text-xs animate-spin">sync</span>
					Fetching models...
				</span>
			{/if}
		</div>

		<select
			id="ai-byok-model-select"
			class="w-full rounded-lg border border-outline-variant/30 bg-surface-container px-3 py-2 text-xs text-on-surface focus:border-primary focus:outline-none"
			value={selectedModel}
			onchange={(e) => handleModelChange((e.currentTarget as HTMLSelectElement).value)}
			{disabled}
		>
			<option value="auto">Automatic (Recommended)</option>
			{#each availableModels as model}
				<option value={model.id}>
					{model.name}
				</option>
			{/each}
		</select>
	</div>
</div>
