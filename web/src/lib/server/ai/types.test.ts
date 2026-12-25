import test from 'node:test';
import assert from 'node:assert/strict';
import {
	detectProvider,
	detectProviderFromKey,
	getConfiguredServerProviders,
	hasServerConfigForProvider
} from './types.ts';

const SERVER_ENV_KEYS = [
	'GEMINI_API_KEY',
	'OPENAI_API_KEY',
	'ANTHROPIC_API_KEY',
	'OPENROUTER_API_KEY',
	'GROQ_API_KEY',
	'DEEPSEEK_API_KEY',
	'OLLAMA_BASE_URL',
	'AI_CUSTOM_BASE_URL'
] as const;

function withClearedAiEnv(fn: () => void): void {
	const saved: Record<string, string | undefined> = {};
	for (const key of SERVER_ENV_KEYS) {
		saved[key] = process.env[key];
		delete process.env[key];
	}
	try {
		fn();
	} finally {
		for (const key of SERVER_ENV_KEYS) {
			if (saved[key] !== undefined) {
				process.env[key] = saved[key];
			} else {
				delete process.env[key];
			}
		}
	}
}

test('detectProviderFromKey detects specific prefixes before generic sk-', () => {
	assert.equal(detectProviderFromKey('sk-or-v1-abcdef'), 'openrouter');
	assert.equal(detectProviderFromKey('sk-ant-api03-abcdef'), 'anthropic');
	assert.equal(detectProviderFromKey('gsk_1234567890'), 'groq');
	assert.equal(detectProviderFromKey('AIzaSyD-1234567890'), 'gemini');
	assert.equal(detectProviderFromKey('sk-proj-1234567890'), 'openai');
	assert.equal(detectProviderFromKey('sk-1234567890'), 'openai');
	assert.equal(detectProviderFromKey('org-1234567890'), 'openai');
	assert.equal(detectProviderFromKey('unknown-key'), null);
});

test('detectProvider identifies keys or falls back to gemini', () => {
	withClearedAiEnv(() => {
		assert.equal(detectProvider('sk-or-v1-123'), 'openrouter');
		assert.equal(detectProvider('sk-ant-123'), 'anthropic');
		assert.equal(detectProvider('gsk_123'), 'groq');
		assert.equal(detectProvider('sk-proj-123'), 'openai');
		assert.equal(detectProvider('AIzaSyD-123'), 'gemini');
		assert.equal(detectProvider('random-key'), 'gemini');
		assert.equal(detectProvider(), 'gemini');
	});
});

test('detectProvider honors explicit provider override for all 8 providers', () => {
	assert.equal(detectProvider('AIzaSyD-key', 'openai'), 'openai');
	assert.equal(detectProvider('sk-key', 'gemini'), 'gemini');
	assert.equal(detectProvider('sk-key', 'deepseek'), 'deepseek');
	assert.equal(detectProvider(undefined, 'anthropic'), 'anthropic');
	assert.equal(detectProvider(undefined, 'openrouter'), 'openrouter');
	assert.equal(detectProvider(undefined, 'groq'), 'groq');
	assert.equal(detectProvider(undefined, 'ollama'), 'ollama');
	assert.equal(detectProvider(undefined, 'custom'), 'custom');
});

test('detectProvider falls back to configured server env vars', () => {
	withClearedAiEnv(() => {
		process.env.ANTHROPIC_API_KEY = 'sk-ant-server';
		assert.deepEqual(getConfiguredServerProviders(), ['anthropic']);
		assert.equal(hasServerConfigForProvider('anthropic'), true);
		assert.equal(hasServerConfigForProvider('ollama'), false);
		assert.equal(detectProvider(), 'anthropic');
	});

	withClearedAiEnv(() => {
		process.env.OLLAMA_BASE_URL = 'http://localhost:11434';
		assert.equal(hasServerConfigForProvider('ollama'), true);
		assert.equal(detectProvider(), 'ollama');
	});
});
