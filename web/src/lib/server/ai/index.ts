import {
	detectProvider,
	getConfiguredServerProviders,
	type AiGenerateInput,
	type AiModelOption,
	type AiParseInput,
	type AiProvider
} from './types.ts';
import { generateRoutineWithGemini, listGeminiModels, parseRoutineWithGemini } from './gemini.ts';
import {
	generateRoutineWithAnthropic,
	listAnthropicModels,
	parseRoutineWithAnthropic
} from './anthropic.ts';
import {
	generateRoutineWithOpenAICompatible,
	listOpenAICompatibleModels,
	parseRoutineWithOpenAICompatible
} from './openaiCompatible.ts';

export * from './types.ts';
export { parseRoutineWithGemini, generateRoutineWithGemini, listGeminiModels } from './gemini.ts';
export { parseRoutineWithOpenAI, generateRoutineWithOpenAI, listOpenAIModels } from './openai.ts';
export {
	parseRoutineWithAnthropic,
	generateRoutineWithAnthropic,
	listAnthropicModels
} from './anthropic.ts';
export {
	parseRoutineWithOpenAICompatible,
	generateRoutineWithOpenAICompatible,
	listOpenAICompatibleModels,
	resolveOpenAICompatibleConfig
} from './openaiCompatible.ts';

export async function listAvailableAiModels(
	apiKey?: string,
	providerPref?: string
): Promise<{ provider: AiProvider; models: AiModelOption[]; serverProviders: AiProvider[] }> {
	const provider = detectProvider(apiKey, providerPref);
	const serverProviders = getConfiguredServerProviders();
	const key = apiKey?.trim() || '';

	if (provider === 'gemini') {
		const effectiveKey = key || process.env.GEMINI_API_KEY?.trim() || '';
		const models = await listGeminiModels(effectiveKey);
		return { provider, models, serverProviders };
	}

	if (provider === 'anthropic') {
		const effectiveKey = key || process.env.ANTHROPIC_API_KEY?.trim() || '';
		const models = await listAnthropicModels(effectiveKey);
		return { provider, models, serverProviders };
	}

	const models = await listOpenAICompatibleModels(provider, key);
	return { provider, models, serverProviders };
}

export async function parseRoutineWithAi(input: AiParseInput): Promise<any> {
	const provider = detectProvider(input.apiKey, input.provider);

	if (provider === 'gemini') {
		return parseRoutineWithGemini(input);
	}
	if (provider === 'anthropic') {
		return parseRoutineWithAnthropic(input);
	}

	return parseRoutineWithOpenAICompatible(provider, input);
}

export async function generateRoutineWithAi(input: AiGenerateInput): Promise<any> {
	const provider = detectProvider(input.apiKey, input.provider);

	if (provider === 'gemini') {
		return generateRoutineWithGemini(input);
	}
	if (provider === 'anthropic') {
		return generateRoutineWithAnthropic(input);
	}

	return generateRoutineWithOpenAICompatible(provider, input);
}
