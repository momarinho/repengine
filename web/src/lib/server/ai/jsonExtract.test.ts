import test from 'node:test';
import assert from 'node:assert/strict';
import { extractJsonObject } from './jsonExtract.ts';

test('extractJsonObject parses plain JSON object', () => {
	const out = extractJsonObject('{"name":"PHUL","sections":[]}', 'Test');
	assert.equal(out.name, 'PHUL');
	assert.deepEqual(out.sections, []);
});

test('extractJsonObject strips markdown json fences', () => {
	const raw = '```json\n{"name":"Upper Lower","sections":[]}\n```';
	const out = extractJsonObject(raw, 'Anthropic');
	assert.equal(out.name, 'Upper Lower');
});

test('extractJsonObject extracts balanced object from prose', () => {
	const raw = 'Here is your plan:\n{"name":"Push Day","notes":"Keep {braces} inside string","sections":[]}\nHope this helps!';
	const out = extractJsonObject(raw, 'Ollama');
	assert.equal(out.name, 'Push Day');
	assert.equal(out.notes, 'Keep {braces} inside string');
});

test('extractJsonObject throws on empty, array, or invalid content', () => {
	assert.throws(() => extractJsonObject('   ', 'Test'), /no valid content/i);
	assert.throws(() => extractJsonObject('[1,2,3]', 'Test'), /not valid JSON/i);
	assert.throws(() => extractJsonObject('not json at all', 'Test'), /not valid JSON/i);
});
