import {
	AI_PROVIDERS,
	detectProviderFromKey,
	getProviderMeta,
	isAiProvider,
	type AiProvider,
	type AiProviderMeta,
	type AiProviderSelection
} from '../../ai/providers.ts';

export {
	AI_PROVIDERS,
	detectProviderFromKey,
	getProviderMeta,
	isAiProvider,
	type AiProvider,
	type AiProviderMeta,
	type AiProviderSelection
};

export type AiModelOption = {
	id: string;
	name: string;
	provider: AiProvider;
	isVision: boolean;
	description?: string;
};

export type AiParseInput = {
	text?: string;
	imageBytesBase64?: string;
	mimeType?: string;
	apiKey?: string;
	provider?: AiProviderSelection;
	model?: string;
};

export type AiGenerateInput = {
	prompt: string;
	goal?: string;
	split?: string;
	level?: string;
	equipment?: string;
	constraints?: string;
	apiKey?: string;
	provider?: AiProviderSelection;
	model?: string;
};

export function hasServerConfigForProvider(provider: AiProvider): boolean {
	switch (provider) {
		case 'gemini':
			return Boolean(process.env.GEMINI_API_KEY?.trim());
		case 'openai':
			return Boolean(process.env.OPENAI_API_KEY?.trim());
		case 'anthropic':
			return Boolean(process.env.ANTHROPIC_API_KEY?.trim());
		case 'openrouter':
			return Boolean(process.env.OPENROUTER_API_KEY?.trim());
		case 'groq':
			return Boolean(process.env.GROQ_API_KEY?.trim());
		case 'deepseek':
			return Boolean(process.env.DEEPSEEK_API_KEY?.trim());
		case 'ollama':
			return Boolean(process.env.OLLAMA_BASE_URL?.trim());
		case 'custom':
			return Boolean(process.env.AI_CUSTOM_BASE_URL?.trim());
	}
}

export function getConfiguredServerProviders(): AiProvider[] {
	return AI_PROVIDERS.map((p) => p.id).filter((id) => hasServerConfigForProvider(id));
}

export function hasAnyServerAiConfig(): boolean {
	return getConfiguredServerProviders().length > 0;
}

export function detectProvider(apiKey?: string, explicitProvider?: string): AiProvider {
	if (isAiProvider(explicitProvider)) {
		return explicitProvider;
	}

	const trimmed = apiKey?.trim();
	if (trimmed) {
		return detectProviderFromKey(trimmed) ?? 'gemini';
	}

	const serverProviders = getConfiguredServerProviders();
	if (serverProviders.length > 0) {
		return serverProviders[0];
	}

	return 'gemini';
}
