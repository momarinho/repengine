import type { AiGenerateInput, AiModelOption, AiParseInput } from './types.ts';
import {
	generateRoutineWithOpenAICompatible,
	listOpenAICompatibleModels,
	parseRoutineWithOpenAICompatible
} from './openaiCompatible.ts';

export async function parseRoutineWithOpenAI(input: AiParseInput): Promise<any> {
	return parseRoutineWithOpenAICompatible('openai', input);
}

export async function generateRoutineWithOpenAI(input: AiGenerateInput): Promise<any> {
	return generateRoutineWithOpenAICompatible('openai', input);
}

export async function listOpenAIModels(apiKey: string): Promise<AiModelOption[]> {
	return listOpenAICompatibleModels('openai', apiKey);
}
