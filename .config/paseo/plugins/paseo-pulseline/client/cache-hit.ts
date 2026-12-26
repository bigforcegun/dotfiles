import type { PulseMetrics } from "./model";

export interface CacheHit {
  readonly value: number;
  /** "upper": the provider omits cache-write tokens, so the true hit share is at most this. */
  readonly bound: "exact" | "upper";
  readonly formula: string;
}

// Codex inputTokens already include cached reads (total = input + output); others report them apart.
const INPUT_INCLUDES_CACHED = new Set(["codex"]);
const CACHE_WRITE_UNREPORTED = new Set(["claude", "opencode"]);

export function cacheHit(provider: string | undefined, totals: PulseMetrics | undefined): CacheHit | undefined {
  const input = totals?.inputTokens?.value;
  const cached = totals?.cachedInputTokens?.value;
  if (!provider || input === undefined || cached === undefined) return undefined;
  const includes = INPUT_INCLUDES_CACHED.has(provider);
  const prompt = includes ? input : input + cached;
  if (!(prompt > 0) || cached > prompt) return undefined;
  return {
    value: cached / prompt,
    bound: CACHE_WRITE_UNREPORTED.has(provider) ? "upper" : "exact",
    formula: includes ? "cached / input (input includes cached)" : "cached / (input + cached)",
  };
}
