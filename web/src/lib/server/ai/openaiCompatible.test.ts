import test from 'node:test';
import assert from 'node:assert/strict';
import {
	parseRoutineWithOpenAICompatible,
	resolveOpenAICompatibleConfig
} from './openaiCompatible.ts';

function withEnv(vars: Record<string, string | undefined>, fn: () => void): void {
	const saved: Record<string, string | undefined> = {};
	for (const [k, v] of Object.entries(vars)) {
		saved[k] = process.env[k];
		if (v === undefined) delete process.env[k];
		else process.env[k] = v;
	}
	try {
		fn();
	} finally {
		for (const [k, v] of Object.entries(saved)) {
			if (v === undefined) delete process.env[k];
			else process.env[k] = v;
		}
	}
}

test('resolveOpenAICompatibleConfig rejects ollama and custom when env URL is unset', () => {
	withEnv({ OLLAMA_BASE_URL: undefined, AI_CUSTOM_BASE_URL: undefined }, () => {
		assert.throws(() => resolveOpenAICompatibleConfig('ollama'), /OLLAMA_BASE_URL/);
		assert.throws(() => resolveOpenAICompatibleConfig('custom'), /AI_CUSTOM_BASE_URL/);
	});
});

test('resolveOpenAICompatibleConfig rejects non-http(s) URLs', () => {
	withEnv({ OLLAMA_BASE_URL: 'file:///etc/passwd', AI_CUSTOM_BASE_URL: 'ftp://example.com/v1' }, () => {
		assert.throws(() => resolveOpenAICompatibleConfig('ollama'), /http:\/\/ or https:\/\//);
		assert.throws(() => resolveOpenAICompatibleConfig('custom'), /http:\/\/ or https:\/\//);
	});
});

test('resolveOpenAICompatibleConfig normalizes ollama and custom env URLs', () => {
	withEnv(
		{
			OLLAMA_BASE_URL: 'http://127.0.0.1:11434///',
			AI_CUSTOM_BASE_URL: 'https://gateway.example.com/openai/v1/'
		},
		() => {
			const ollama = resolveOpenAICompatibleConfig('ollama');
			assert.equal(ollama.baseUrl, 'http://127.0.0.1:11434/v1');
			assert.equal(ollama.origin, 'http://127.0.0.1:11434');
			assert.equal(ollama.apiKey, '');

			const custom = resolveOpenAICompatibleConfig('custom', 'opt-key');
			assert.equal(custom.baseUrl, 'https://gateway.example.com/openai/v1');
			assert.equal(custom.apiKey, 'opt-key');
		}
	);
});

test('resolveOpenAICompatibleConfig uses hardcoded cloud URLs and requires keys', () => {
	withEnv(
		{
			OPENROUTER_API_KEY: undefined,
			GROQ_API_KEY: undefined,
			DEEPSEEK_API_KEY: undefined
		},
		() => {
			assert.throws(() => resolveOpenAICompatibleConfig('openrouter'), /OpenRouter API key/);
			assert.equal(
				resolveOpenAICompatibleConfig('openrouter', 'sk-or-1').baseUrl,
				'https://openrouter.ai/api/v1'
			);
			assert.equal(
				resolveOpenAICompatibleConfig('groq', 'gsk_1').baseUrl,
				'https://api.groq.com/openai/v1'
			);
			assert.equal(
				resolveOpenAICompatibleConfig('deepseek', 'sk-1').baseUrl,
				'https://api.deepseek.com/v1'
			);
		}
	);
});

test('parseRoutineWithOpenAICompatible rejects image scanning on DeepSeek', async () => {
	await assert.rejects(
		() =>
			parseRoutineWithOpenAICompatible('deepseek', {
				apiKey: 'sk-deepseek',
				imageBytesBase64: 'ZmFrZQ==',
				mimeType: 'image/jpeg'
			}),
		/DeepSeek does not currently support image scanning/i
	);
});
