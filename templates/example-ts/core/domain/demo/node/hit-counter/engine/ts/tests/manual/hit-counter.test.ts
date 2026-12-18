// @engine engine.hit-counter.ts
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { increment, read, reset } from "../../src/hit-counter.ts";
import { command } from "../../src/redis.ts";

const load = (name: string) =>
  JSON.parse(readFileSync(new URL(`../../../../tests/scenarios/${name}`, import.meta.url), "utf8")).scenarios;
// Hand-written ones have steps with values; generated ones come from the node catalog.
const scenarios = load("manual.json");
const generated = load("generated.json");

// Without Redis the tests are skipped with the reason, never failed.
const skip = await command("PING").then(
  () => false,
  (error) => `Redis unavailable (${error.code ?? error.message})`,
);

const actions: Record<string, (key: string) => Promise<number>> = { increment, reset };

for (const scenario of scenarios) {
  test(scenario.id, { skip }, async () => {
    // Keys of this run only, deleted at the end.
    const keyFor = (key: string) => (key === "" ? "" : `${scenario.id}:${process.pid}:${key}`);
    const used = new Set<string>();
    try {
      for (const step of scenario.steps) {
        const key = keyFor(step.key);
        if (step.error) {
          await assert.rejects(async () => actions[step.event](key), { message: step.error });
          continue;
        }
        used.add(key);
        assert.equal(await actions[step.event](key), step.expect);
        // @rule r.hit-counter.non-negative@1
        assert.ok((await read(key)) >= 0);
      }
    } finally {
      for (const key of used) await reset(key);
    }
  });
}

// Concrete input of each limit of the catalog.
const limits: Record<string, string> = { "l.empty-key": "" };

for (const scenario of generated) {
  // Data scenarios do not apply: the engine does not store arbitrary values.
  if (scenario.kind === "data") continue;
  test(scenario.id, { skip }, async () => {
    if (scenario.kind === "limit") {
      const input = limits[scenario.covers[0]];
      assert.notEqual(input, undefined, `missing input for limit ${scenario.covers[0]}`);
      await assert.rejects(async () => increment(input), { message: scenario.expect.error });
      return;
    }
    const key = `${scenario.id}:${process.pid}`;
    try {
      for (const event of scenario.setup ?? []) await actions[event](key);
      await actions[scenario.event](key);
      // @rule r.hit-counter.non-negative@1
      assert.ok((await read(key)) >= 0);
    } finally {
      await reset(key);
    }
  });
}
