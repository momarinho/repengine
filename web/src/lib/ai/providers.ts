export type AiProvider =
	| 'gemini'
	| 'openai'
	| 'anthropic'
	| 'openrouter'
	| 'groq'
	| 'deepseek'
	| 'ollama'
	| 'custom';

export type AiProviderSelection = 'auto' | AiProvider;

export type AiProviderMeta = {
	id: AiProvider;
	label: string;
	shortLabel: string;
	placeholder: string;
	requiresKey: boolean;
	serverOnlyBaseUrl: boolean;
	supportsVision: boolean;
	docsUrl?: string;
	hint: string;
};

export const AI_PROVIDERS: ReadonlyArray<AiProviderMeta> = [
	{
		id: 'gemini',
		label: 'Google Gemini',
		shortLabel: 'Gemini',
		placeholder: 'AIzaSy...',
		requiresKey: true,
		serverOnlyBaseUrl: false,
		supportsVision: true,
		docsUrl: 'https://aistudio.google.com/app/apikey',
		hint: 'Free tier available. Supports photo scanning and text generation.'
	},
	{
		id: 'openai',
		label: 'OpenAI',
		shortLabel: 'OpenAI',
		placeholder: 'sk-...',
		requiresKey: true,
		serverOnlyBaseUrl: false,
		supportsVision: true,
		docsUrl: 'https://platform.openai.com/api-keys',
		hint: 'Supports GPT-4o / GPT-4.1 with vision and structured JSON output.'
	},
	{
		id: 'anthropic',
		label: 'Anthropic (Claude)',
		shortLabel: 'Claude',
		placeholder: 'sk-ant-...',
		requiresKey: true,
		serverOnlyBaseUrl: false,
		supportsVision: true,
		docsUrl: 'https://console.anthropic.com/settings/keys',
		hint: 'Supports Claude models with vision and routine generation.'
	},
	{
		id: 'openrouter',
		label: 'OpenRouter',
		shortLabel: 'OpenRouter',
		placeholder: 'sk-or-v1-...',
		requiresKey: true,
		serverOnlyBaseUrl: false,
		supportsVision: true,
		docsUrl: 'https://openrouter.ai/keys',
		hint: 'Single key for Gemini, Claude, GPT, DeepSeek, Llama, and more.'
	},
	{
		id: 'groq',
		label: 'Groq',
		shortLabel: 'Groq',
		placeholder: 'gsk_...',
		requiresKey: true,
		serverOnlyBaseUrl: false,
		supportsVision: true,
		docsUrl: 'https://console.groq.com/keys',
		hint: 'Ultra-fast inference for Llama and other open-weight models.'
	},
	{
		id: 'deepseek',
		label: 'DeepSeek',
		shortLabel: 'DeepSeek',
		placeholder: 'sk-...',
		requiresKey: true,
		serverOnlyBaseUrl: false,
		supportsVision: false,
		docsUrl: 'https://platform.deepseek.com/api_keys',
		hint: 'Text-only (select explicitly since keys also start with sk-).'
	},
	{
		id: 'ollama',
		label: 'Ollama (Server Env)',
		shortLabel: 'Ollama',
		placeholder: 'Optional key',
		requiresKey: false,
		serverOnlyBaseUrl: true,
		supportsVision: true,
		hint: 'Enabled via OLLAMA_BASE_URL in server .env.'
	},
	{
		id: 'custom',
		label: 'Custom OpenAI-Compatible (Server Env)',
		shortLabel: 'Custom',
		placeholder: 'Optional key',
		requiresKey: false,
		serverOnlyBaseUrl: true,
		supportsVision: true,
		hint: 'Enabled via AI_CUSTOM_BASE_URL in server .env.'
	}
];

const PROVIDER_MAP = new Map<AiProvider, AiProviderMeta>(AI_PROVIDERS.map((p) => [p.id, p]));

export function isAiProvider(value: unknown): value is AiProvider {
	return typeof value === 'string' && PROVIDER_MAP.has(value as AiProvider);
}

export function getProviderMeta(provider: AiProvider): AiProviderMeta {
	return PROVIDER_MAP.get(provider) ?? AI_PROVIDERS[0];
}

export function detectProviderFromKey(apiKey?: string): AiProvider | null {
	const trimmed = apiKey?.trim();
	if (!trimmed) return null;

	// More specific sk- prefixes MUST be checked before generic sk-.
	if (trimmed.startsWith('sk-or-')) return 'openrouter';
	if (trimmed.startsWith('sk-ant-')) return 'anthropic';
	if (trimmed.startsWith('gsk_')) return 'groq';
	if (trimmed.startsWith('AIza')) return 'gemini';
	if (trimmed.startsWith('sk-') || trimmed.startsWith('org-') || trimmed.startsWith('proj_')) {
		return 'openai';
	}

	return null;
}
