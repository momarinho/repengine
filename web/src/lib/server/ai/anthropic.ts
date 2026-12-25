import { enrichAiRoutineWithCatalog } from './catalogPrompt.ts';
import { extractJsonObject } from './jsonExtract.ts';
import {
	buildGenerateRoutinePrompt,
	buildParseRoutinePrompt,
	ROUTINE_JSON_SCHEMA_PROMPT
} from './prompts.ts';
import type { AiGenerateInput, AiModelOption, AiParseInput } from './types.ts';

const ANTHROPIC_MESSAGES_URL = 'https://api.anthropic.com/v1/messages';
const ANTHROPIC_MODELS_URL = 'https://api.anthropic.com/v1/models';
const ANTHROPIC_VERSION = '2023-06-01';

const DEFAULT_ANTHROPIC_MODELS = [
	'claude-sonnet-4-20250514',
	'claude-3-7-sonnet-latest',
	'claude-3-5-sonnet-latest',
	'claude-3-5-haiku-latest'
];

type AnthropicImageMime = 'image/jpeg' | 'image/png' | 'image/gif' | 'image/webp';

function normalizeAnthropicMime(mimeType?: string): AnthropicImageMime {
	const clean = mimeType?.toLowerCase().trim();
	if (clean === 'image/png' || clean === 'image/gif' || clean === 'image/webp') {
		return clean;
	}
	return 'image/jpeg';
}

function resolveAnthropicApiKey(clientApiKey?: string): string {
	const key = clientApiKey?.trim() || process.env.ANTHROPIC_API_KEY?.trim() || '';
	if (!key) {
		throw new Error(
			'Anthropic API key not configured. Provide an sk-ant-... key in the BYOK field or set ANTHROPIC_API_KEY in .env.'
		);
	}
	return key;
}

export async function parseRoutineWithAnthropic(input: AiParseInput): Promise<any> {
	const apiKey = resolveAnthropicApiKey(input.apiKey);
	const content: Array<Record<string, unknown>> = [];

	if (input.imageBytesBase64) {
		content.push({
			type: 'image',
			source: {
				type: 'base64',
				media_type: normalizeAnthropicMime(input.mimeType),
				data: input.imageBytesBase64
			}
		});
	}

	content.push({
		type: 'text',
		text: buildParseRoutinePrompt(input.text)
	});

	const raw = await callAnthropic(apiKey, content, input.model);
	return enrichAiRoutineWithCatalog(raw);
}

export async function generateRoutineWithAnthropic(input: AiGenerateInput): Promise<any> {
	const apiKey = resolveAnthropicApiKey(input.apiKey);
	const raw = await callAnthropic(
		apiKey,
		[{ type: 'text', text: buildGenerateRoutinePrompt(input) }],
		input.model
	);
	return enrichAiRoutineWithCatalog(raw);
}

export async function listAnthropicModels(apiKey: string): Promise<AiModelOption[]> {
	let modelIds = DEFAULT_ANTHROPIC_MODELS;

	if (apiKey?.trim()) {
		try {
			const res = await fetch(ANTHROPIC_MODELS_URL, {
				method: 'GET',
				headers: {
					'x-api-key': apiKey.trim(),
					'anthropic-version': ANTHROPIC_VERSION
				},
				signal: AbortSignal.timeout(3500)
			});

			if (res.ok) {
				const data: any = await res.json();
				if (Array.isArray(data?.data)) {
					const remoteIds = data.data
						.map((m: any) => (typeof m?.id === 'string' ? m.id.trim() : ''))
						.filter((id: string) => Boolean(id) && id.includes('claude'));
					if (remoteIds.length > 0) {
						modelIds = Array.from(new Set([...remoteIds, ...DEFAULT_ANTHROPIC_MODELS]));
					}
				}
			}
		} catch {
			// Fall back to curated defaults
		}
	}

	return modelIds.map((id) => {
		let name = id;
		if (id === 'claude-sonnet-4-20250514') name = 'Claude Sonnet 4 (Recommended Default)';
		else if (id === 'claude-3-7-sonnet-latest') name = 'Claude 3.7 Sonnet';
		else if (id === 'claude-3-5-sonnet-latest') name = 'Claude 3.5 Sonnet';
		else if (id === 'claude-3-5-haiku-latest') name = 'Claude 3.5 Haiku (Faster)';

		return {
			id,
			name,
			provider: 'anthropic',
			isVision: true
		};
	});
}

async function callAnthropic(
	apiKey: string,
	content: Array<Record<string, unknown>>,
	explicitModel?: string
): Promise<any> {
	const model = explicitModel?.trim() || process.env.ANTHROPIC_MODEL?.trim() || 'claude-sonnet-4-20250514';

	const response = await fetch(ANTHROPIC_MESSAGES_URL, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json',
			'x-api-key': apiKey,
			'anthropic-version': ANTHROPIC_VERSION
		},
		body: JSON.stringify({
			model,
			system: ROUTINE_JSON_SCHEMA_PROMPT,
			max_tokens: 8192,
			temperature: 0.1,
			messages: [{ role: 'user', content }]
		})
	});

	if (!response.ok) {
		const errorData: unknown = await response.json().catch(() => null);
		const apiMessage =
			typeof errorData === 'object' &&
			errorData !== null &&
			'error' in errorData &&
			typeof errorData.error === 'object' &&
			errorData.error !== null &&
			'message' in errorData.error &&
			typeof errorData.error.message === 'string'
				? errorData.error.message
				: null;
		throw new Error(apiMessage || `Anthropic API error (HTTP ${response.status})`);
	}

	const result: unknown = await response.json();
	const textParts: string[] = [];
	if (
		typeof result === 'object' &&
		result !== null &&
		'content' in result &&
		Array.isArray(result.content)
	) {
		for (const block of result.content) {
			if (
				typeof block === 'object' &&
				block !== null &&
				'type' in block &&
				block.type === 'text' &&
				'text' in block &&
				typeof block.text === 'string'
			) {
				textParts.push(block.text);
			}
		}
	}

	return extractJsonObject(textParts.join('\n'), 'Anthropic');
}
