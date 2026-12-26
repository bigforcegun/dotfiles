import { describe, expect, it } from "vitest";
import { cacheHit } from "./cache-hit";
import { buildPulseView } from "./pulse-view";
import { TimelineStore } from "./store";

const totals = (input: number, cached: number) => ({ inputTokens: { value: input }, cachedInputTokens: { value: cached } });

describe("cache hit share", () => {
  it("treats Codex input as already including cached reads", () => {
    expect(cacheHit("codex", totals(38163, 31809))).toMatchObject({ bound: "exact", formula: expect.stringContaining("input includes cached") });
    expect(cacheHit("codex", totals(38163, 31809))!.value).toBeCloseTo(31809 / 38163);
  });

  it("adds cached to input elsewhere and marks unreported cache writes as an upper bound", () => {
    expect(cacheHit("antigravity", totals(7805, 541243))).toMatchObject({ bound: "exact", value: 541243 / (7805 + 541243) });
    expect(cacheHit("claude", totals(100, 300))).toMatchObject({ bound: "upper", value: .75 });
    expect(cacheHit("opencode", totals(100, 300))?.bound).toBe("upper");
  });

  it("stays unavailable without both sums, a prompt, or a consistent Codex split", () => {
    expect(cacheHit("claude", { inputTokens: { value: 10 } })).toBeUndefined();
    expect(cacheHit(undefined, totals(1, 1))).toBeUndefined();
    expect(cacheHit("claude", totals(0, 0))).toBeUndefined();
    expect(cacheHit("codex", totals(10, 20))).toBeUndefined();
  });

  it("shows the share in the cache cell and keeps token sums in the hint", () => {
    const store = new TimelineStore("");
    store.updateAgent({ provider: "claude" });
    store.ingestLive({ epoch: "e", timestamp: 1000, event: { type: "turn_started", provider: "claude", turnId: "t" } });
    store.ingestLive({ epoch: "e", timestamp: 3000, event: { type: "turn_completed", provider: "claude", turnId: "t", usage: { inputTokens: 100, cachedInputTokens: 300, outputTokens: 50 } } });
    const cell = buildPulseView(store.snapshot()).metrics.find(line => line.id === "cache")!;
    expect(cell.value).toBe("≤75%");
    expect(cell.hint).toContain("cache writes not reported");
    expect(cell.hint).toContain("Chat sum 300");
  });
});
