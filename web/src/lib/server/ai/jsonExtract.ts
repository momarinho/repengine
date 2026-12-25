function stripCodeFences(text: string): string {
	const trimmed = text.trim();
	const fenced = trimmed.match(/^```(?:json)?\s*([\s\S]*?)\s*```$/i);
	if (fenced?.[1]) {
		return fenced[1].trim();
	}
	return trimmed;
}

function sliceBalancedJsonObject(text: string): string | null {
	const start = text.indexOf('{');
	if (start === -1) return null;

	let depth = 0;
	let inString = false;
	let escaped = false;

	for (let i = start; i < text.length; i++) {
		const ch = text[i];

		if (inString) {
			if (escaped) {
				escaped = false;
			} else if (ch === '\\') {
				escaped = true;
			} else if (ch === '"') {
				inString = false;
			}
			continue;
		}

		if (ch === '"') {
			inString = true;
		} else if (ch === '{') {
			depth += 1;
		} else if (ch === '}') {
			depth -= 1;
			if (depth === 0) {
				return text.slice(start, i + 1);
			}
		}
	}

	return null;
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

export function extractJsonObject(rawText: string, providerLabel: string): any {
	const trimmed = rawText?.trim();
	if (!trimmed) {
		throw new Error(`${providerLabel} returned no valid content.`);
	}

	const cleaned = stripCodeFences(trimmed);

	try {
		const parsed: unknown = JSON.parse(cleaned);
		if (isPlainObject(parsed)) {
			return parsed;
		}
	} catch {
		// Fall through to balanced-brace extraction for prose-wrapped responses.
	}

	const sliced = sliceBalancedJsonObject(cleaned);
	if (sliced) {
		try {
			const parsed: unknown = JSON.parse(sliced);
			if (isPlainObject(parsed)) {
				return parsed;
			}
		} catch {
			// Fall through to standard error.
		}
	}

	throw new Error(`${providerLabel} returned a format that is not valid JSON.`);
}
