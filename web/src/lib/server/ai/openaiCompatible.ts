import { enrichAiRoutineWithCatalog } from './catalogPrompt.ts';
import { extractJsonObject } from './jsonExtract.ts';
import {
	buildGenerateRoutinePrompt,
	buildParseRoutinePrompt,
	ROUTINE_JSON_SCHEMA_PROMPT
} from './prompts.ts';
import { getProviderMeta, type AiGenerateInput, type AiModelOption, type AiParseInput } from './types.ts';

export type OpenAICompatibleProvider =
	| 'openai'
	| 'openrouter'
	| 'groq'
	| 'deepseek'
	| 'ollama'
	| 'custom';

export type ResolvedOpenAICompatibleConfig = {
	provider: OpenAICompatibleProvider;
	label: string;
	baseUrl: string;
	origin: string;
	apiKey: string;
	defaultModel: string;
	extraHeaders: Record<string, string>;
};

function normalizeBaseUrl(raw: string, label: string, ensureV1: boolean): { baseUrl: string; origin: string } {
	let parsed: URL;
	try {
		parsed = new URL(raw.trim());
	} catch {
		throw new Error(`${label} base URL is invalid. Expected an http(s) URL in server environment.`);
	}

	if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
		throw new Error(`${label} base URL must use http:// or https:// protocol.`);
	}

	const cleanPath = parsed.pathname.replace(/\/+$/, '');
	const finalPath = ensureV1 && !cleanPath.endsWith('/v1') ? `${cleanPath}/v1` : cleanPath;
	return {
		baseUrl: `${parsed.origin}${finalPath}`,
		origin: parsed.origin
	};
}

export function resolveOpenAICompatibleConfig(
	provider: OpenAICompatibleProvider,
	clientApiKey?: string
): ResolvedOpenAICompatibleConfig {
	const meta = getProviderMeta(provider);
	const keyOverride = clientApiKey?.trim() || '';

	switch (provider) {
		case 'openai': {
			const apiKey = keyOverride || process.env.OPENAI_API_KEY?.trim() || '';
			if (!apiKey) {
				throw new Error(
					'OpenAI API key not configured. Provide an sk-... key in the BYOK field or set OPENAI_API_KEY in .env.'
				);
			}
			return {
				provider,
				label: meta.label,
				baseUrl: 'https://api.openai.com/v1',
				origin: 'https://api.openai.com',
				apiKey,
				defaultModel: process.env.OPENAI_MODEL?.trim() || 'gpt-4o-mini',
				extraHeaders: {}
			};
		}
		case 'openrouter': {
			const apiKey = keyOverride || process.env.OPENROUTER_API_KEY?.trim() || '';
			if (!apiKey) {
				throw new Error(
					'OpenRouter API key not configured. Provide an sk-or-... key in the BYOK field or set OPENROUTER_API_KEY in .env.'
				);
			}
			return {
				provider,
				label: meta.label,
				baseUrl: 'https://openrouter.ai/api/v1',
				origin: 'https://openrouter.ai',
				apiKey,
				defaultModel: process.env.OPENROUTER_MODEL?.trim() || 'google/gemini-2.5-flash',
				extraHeaders: {
					'HTTP-Referer': 'https://repengine.app',
					'X-Title': 'RepEngine'
				}
			};
		}
		case 'groq': {
			const apiKey = keyOverride || process.env.GROQ_API_KEY?.trim() || '';
			if (!apiKey) {
				throw new Error(
					'Groq API key not configured. Provide a gsk_... key in the BYOK field or set GROQ_API_KEY in .env.'
				);
			}
			return {
				provider,
				label: meta.label,
				baseUrl: 'https://api.groq.com/openai/v1',
				origin: 'https://api.groq.com',
				apiKey,
				defaultModel: process.env.GROQ_MODEL?.trim() || 'llama-3.3-70b-versatile',
				extraHeaders: {}
			};
		}
		case 'deepseek': {
			const apiKey = keyOverride || process.env.DEEPSEEK_API_KEY?.trim() || '';
			if (!apiKey) {
				throw new Error(
					'DeepSeek API key not configured. Provide an sk-... key in the BYOK field or set DEEPSEEK_API_KEY in .env.'
				);
			}
			return {
				provider,
				label: meta.label,
				baseUrl: 'https://api.deepseek.com/v1',
				origin: 'https://api.deepseek.com',
				apiKey,
				defaultModel: process.env.DEEPSEEK_MODEL?.trim() || 'deepseek-chat',
				extraHeaders: {}
			};
		}
		case 'ollama': {
			const envUrl = process.env.OLLAMA_BASE_URL?.trim();
			if (!envUrl) {
				throw new Error(
					'Ollama is not enabled on this server. Set OLLAMA_BASE_URL in the server environment to enable it.'
				);
			}
			const { baseUrl, origin } = normalizeBaseUrl(envUrl, meta.label, true);
			return {
				provider,
				label: meta.label,
				baseUrl,
				origin,
				apiKey: keyOverride || process.env.OLLAMA_API_KEY?.trim() || '',
				defaultModel: process.env.OLLAMA_MODEL?.trim() || 'llama3.2-vision',
				extraHeaders: {}
			};
		}
		case 'custom': {
			const envUrl = process.env.AI_CUSTOM_BASE_URL?.trim();
			if (!envUrl) {
				throw new Error(
					'Custom AI endpoint is not enabled on this server. Set AI_CUSTOM_BASE_URL in the server environment to enable it.'
				);
			}
			const { baseUrl, origin } = normalizeBaseUrl(envUrl, meta.label, false);
			return {
				provider,
				label: meta.label,
				baseUrl,
				origin,
				apiKey: keyOverride || process.env.AI_CUSTOM_API_KEY?.trim() || '',
				defaultModel: process.env.AI_CUSTOM_MODEL?.trim() || 'default',
				extraHeaders: {}
			};
		}
	}
}

export async function parseRoutineWithOpenAICompatible(
	provider: OpenAICompatibleProvider,
	input: AiParseInput
): Promise<any> {
	if (input.imageBytesBase64 && provider === 'deepseek') {
		throw new Error(
			'DeepSeek does not currently support image scanning. Use text input or switch to Gemini, OpenAI, Anthropic, OpenRouter, or Groq.'
		);
	}

	const config = resolveOpenAICompatibleConfig(provider, input.apiKey);
	const userContent: Array<Record<string, unknown>> = [];

	if (input.imageBytesBase64) {
		const rawMime = input.mimeType?.toLowerCase().trim();
		const mime = rawMime && rawMime.startsWith('image/') ? rawMime : 'image/jpeg';
		userContent.push({
			type: 'image_url',
			image_url: {
				url: `data:${mime};base64,${input.imageBytesBase64}`
			}
		});
	}

	userContent.push({
		type: 'text',
		text: buildParseRoutinePrompt(input.text)
	});

	const raw = await callOpenAICompatible(
		config,
		[
			{ role: 'system', content: ROUTINE_JSON_SCHEMA_PROMPT },
			{ role: 'user', content: userContent }
		],
		input.model
	);
	return enrichAiRoutineWithCatalog(raw);
}

export async function generateRoutineWithOpenAICompatible(
	provider: OpenAICompatibleProvider,
	input: AiGenerateInput
): Promise<any> {
	const config = resolveOpenAICompatibleConfig(provider, input.apiKey);
	const raw = await callOpenAICompatible(
		config,
		[
			{ role: 'system', content: ROUTINE_JSON_SCHEMA_PROMPT },
			{ role: 'user', content: buildGenerateRoutinePrompt(input) }
		],
		input.model
	);
	return enrichAiRoutineWithCatalog(raw);
}

const DEFAULT_MODELS: Record<OpenAICompatibleProvider, string[]> = {
	openai: ['gpt-4o-mini', 'gpt-4o', 'gpt-4.1-mini', 'o3-mini'],
	openrouter: [
		'google/gemini-2.5-flash',
		'anthropic/claude-sonnet-4',
		'openai/gpt-4o-mini',
		'deepseek/deepseek-chat-v3-0324',
		'meta-llama/llama-4-scout'
	],
	groq: ['llama-3.3-70b-versatile', 'meta-llama/llama-4-scout-17b-16e-instruct', 'llama-3.1-8b-instant'],
	deepseek: ['deepseek-chat', 'deepseek-reasoner'],
	ollama: ['llama3.2-vision', 'qwen2.5:14b', 'llama3.1:8b'],
	custom: []
};

function isVisionModel(provider: OpenAICompatibleProvider, id: string): boolean {
	if (provider === 'deepseek') return false;
	const lower = id.toLowerCase();
	if (provider === 'openai') {
		return lower.includes('4o') || lower.includes('4.1') || lower.includes('gpt-5');
	}
	if (provider === 'ollama') {
		return lower.includes('vision') || lower.includes('llava') || lower.includes('gemma3');
	}
	if (provider === 'groq') {
		return lower.includes('vision') || lower.includes('llama-4');
	}
	if (provider === 'openrouter') {
		return (
			lower.includes('gemini') ||
			lower.includes('claude') ||
			lower.includes('gpt-4o') ||
			lower.includes('gpt-4.1') ||
			lower.includes('vision') ||
			lower.includes('llama-4')
		);
	}
	return true;
}

function formatModelLabel(provider: OpenAICompatibleProvider, id: string): string {
	if (provider === 'openai') {
		if (id === 'gpt-4o-mini') return 'GPT-4o mini (Recommended Default)';
		if (id === 'gpt-4o') return 'GPT-4o (Vision & Advanced Reasoning)';
		if (id === 'gpt-4.1-mini') return 'GPT-4.1 mini';
		if (id === 'o3-mini') return 'o3-mini (Reasoning)';
		if (id === 'o1-mini') return 'o1-mini';
		if (id === 'o1') return 'o1 (Deep Reasoning)';
	}
	if (provider === 'deepseek') {
		if (id === 'deepseek-chat') return 'DeepSeek Chat (V3)';
		if (id === 'deepseek-reasoner') return 'DeepSeek Reasoner (R1)';
	}
	return id;
}

function filterAndSortModels(provider: OpenAICompatibleProvider, ids: string[]): string[] {
	if (provider === 'openai') {
		const filtered = ids.filter((id) => {
			const lower = id.toLowerCase();
			return (
				(lower.startsWith('gpt-4o') ||
					lower.startsWith('gpt-4.1') ||
					lower.startsWith('gpt-5') ||
					lower.startsWith('o1') ||
					lower.startsWith('o3') ||
					lower.startsWith('o4') ||
					lower.startsWith('chatgpt-4o')) &&
				!lower.includes('realtime') &&
				!lower.includes('audio') &&
				!lower.includes('transcription') &&
				!lower.includes('tts') &&
				!lower.includes('search')
			);
		});
		return filtered.sort((a, b) => {
			const score = (m: string) => {
				if (m === 'gpt-4o-mini') return 100;
				if (m.startsWith('gpt-4o-mini')) return 95;
				if (m === 'gpt-4.1-mini') return 90;
				if (m === 'gpt-4o') return 85;
				if (m.startsWith('gpt-4.1')) return 80;
				if (m.startsWith('gpt-5')) return 75;
				if (m.includes('o3-mini')) return 60;
				if (m.includes('o1-mini')) return 50;
				return 10;
			};
			return score(b) - score(a);
		});
	}

	if (provider === 'groq') {
		return ids.filter((id) => {
			const lower = id.toLowerCase();
			return (
				!lower.includes('whisper') &&
				!lower.includes('tts') &&
				!lower.includes('guard') &&
				!lower.includes('prompt-guard')
			);
		});
	}

	if (provider === 'openrouter') {
		const defaults = DEFAULT_MODELS.openrouter;
		const prioritized = ids.sort((a, b) => {
			const score = (m: string) => {
				const lower = m.toLowerCase();
				if (defaults.includes(m)) return 200 - defaults.indexOf(m);
				if (lower.startsWith('google/gemini-2.5')) return 120;
				if (lower.startsWith('anthropic/claude')) return 110;
				if (lower.startsWith('openai/gpt-4o')) return 100;
				if (lower.startsWith('deepseek/')) return 90;
				if (lower.startsWith('meta-llama/llama-4')) return 80;
				return 10;
			};
			return score(b) - score(a);
		});
		return prioritized.slice(0, 25);
	}

	return ids;
}

export async function listOpenAICompatibleModels(
	provider: OpenAICompatibleProvider,
	apiKey?: string
): Promise<AiModelOption[]> {
	if (provider === 'ollama' && !process.env.OLLAMA_BASE_URL?.trim()) {
		return [];
	}
	if (provider === 'custom' && !process.env.AI_CUSTOM_BASE_URL?.trim()) {
		return [];
	}

	const defaults =
		provider === 'custom' && process.env.AI_CUSTOM_MODEL?.trim()
			? [process.env.AI_CUSTOM_MODEL.trim()]
			: DEFAULT_MODELS[provider];

	let modelIds = defaults;

	try {
		const config = resolveOpenAICompatibleConfig(provider, apiKey);
		const headers: Record<string, string> = { ...config.extraHeaders };
		if (config.apiKey) {
			headers.Authorization = `Bearer ${config.apiKey}`;
		}

		const res = await fetch(`${config.baseUrl}/models`, {
			method: 'GET',
			headers,
			signal: AbortSignal.timeout(3500)
		});

		if (res.ok) {
			const data: any = await res.json();
			if (Array.isArray(data?.data)) {
				const rawIds = data.data
					.map((m: any) => (typeof m?.id === 'string' ? m.id.trim() : ''))
					.filter(Boolean);
				const curated = filterAndSortModels(provider, rawIds);
				if (curated.length > 0) {
					modelIds =
						provider === 'ollama'
							? Array.from(new Set(curated))
							: Array.from(new Set([...curated, ...defaults]));
				}
			}
		} else if (provider === 'ollama') {
			const tagsRes = await fetch(`${config.origin}/api/tags`, {
				method: 'GET',
				signal: AbortSignal.timeout(3500)
			});
			if (tagsRes.ok) {
				const tagsData: any = await tagsRes.json();
				if (Array.isArray(tagsData?.models)) {
					const names = tagsData.models
						.map((m: any) => (typeof m?.name === 'string' ? m.name.trim() : ''))
						.filter(Boolean);
					if (names.length > 0) {
						modelIds = Array.from(new Set(names));
					}
				}
			}
		}
	} catch {
		// Fall back to curated defaults
	}

	return modelIds.map((id) => ({
		id,
		name: formatModelLabel(provider, id),
		provider,
		isVision: isVisionModel(provider, id)
	}));
}

async function readApiErrorMessage(response: Response): Promise<string | null> {
	const errorData: unknown = await response.json().catch(() => null);
	if (
		typeof errorData === 'object' &&
		errorData !== null &&
		'error' in errorData &&
		typeof errorData.error === 'object' &&
		errorData.error !== null &&
		'message' in errorData.error &&
		typeof errorData.error.message === 'string'
	) {
		return errorData.error.message;
	}
	if (
		typeof errorData === 'object' &&
		errorData !== null &&
		'message' in errorData &&
		typeof errorData.message === 'string'
	) {
		return errorData.message;
	}
	return null;
}

function extractChatContent(result: unknown): string | null {
	if (
		typeof result === 'object' &&
		result !== null &&
		'choices' in result &&
		Array.isArray(result.choices) &&
		result.choices[0] &&
		typeof result.choices[0] === 'object' &&
		'message' in result.choices[0] &&
		result.choices[0].message &&
		typeof result.choices[0].message === 'object' &&
		'content' in result.choices[0].message &&
		typeof result.choices[0].message.content === 'string'
	) {
		return result.choices[0].message.content;
	}
	return null;
}

async function callOpenAICompatible(
	config: ResolvedOpenAICompatibleConfig,
	messages: Array<Record<string, unknown>>,
	explicitModel?: string
): Promise<any> {
	const model = explicitModel?.trim() || config.defaultModel;
	const url = `${config.baseUrl}/chat/completions`;

	const headers: Record<string, string> = {
		'Content-Type': 'application/json',
		...config.extraHeaders
	};
	if (config.apiKey) {
		headers.Authorization = `Bearer ${config.apiKey}`;
	}

	let response = await fetch(url, {
		method: 'POST',
		headers,
		body: JSON.stringify({
			model,
			messages,
			temperature: 0.1,
			response_format: { type: 'json_object' }
		})
	});

	if (!response.ok && response.status === 400) {
		const apiMessage = (await readApiErrorMessage(response.clone())) || '';
		const msgLower = apiMessage.toLowerCase();
		if (
			msgLower.includes('response_format') ||
			msgLower.includes('json_object') ||
			msgLower.includes('temperature') ||
			msgLower.includes('unsupported')
		) {
			response = await fetch(url, {
				method: 'POST',
				headers,
				body: JSON.stringify({ model, messages })
			});
		}
	}

	if (!response.ok) {
		const apiMessage = await readApiErrorMessage(response);
		throw new Error(apiMessage || `${config.label} API error (HTTP ${response.status})`);
	}

	const result: unknown = await response.json();
	const rawText = extractChatContent(result) ?? '';
	return extractJsonObject(rawText, config.label);
}
