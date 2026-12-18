// @engine engine.hit-counter.ts
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { increment, read, reset } from "../../src/hit-counter.ts";
import { command } from "../../src/redis.ts";

const file = new URL("../../../../tests/scenarios/scenarios.json", import.meta.url);
const { scenarios } = JSON.parse(readFileSync(file, "utf8"));

// Sem Redis os testes são ignorados com o motivo, nunca reprovados.
const skip = await command("PING").then(
  () => false,
  (error) => `Redis indisponível (${error.code ?? error.message})`,
);

const actions: Record<string, (key: string) => Promise<number>> = { increment, reset };

for (const scenario of scenarios) {
  test(scenario.id, { skip }, async () => {
    // Chaves próprias de cada execução, apagadas no fim.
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
