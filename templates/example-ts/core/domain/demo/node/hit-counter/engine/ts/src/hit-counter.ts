// @engine engine.hit-counter.ts
import { command } from "./redis.ts";

const PREFIX = "arch-lod-demo:hit:";

function keyOf(key: string): string {
  if (key === "") throw new Error("INVALID_KEY");
  return PREFIX + key;
}

// @rule r.hit-counter.increment-by-one@1
export async function increment(key: string): Promise<number> {
  return Number(await command("INCR", keyOf(key)));
}

// @rule r.hit-counter.non-negative@1
// Resetting deletes the key: there is no operation that decreases the counter.
export async function reset(key: string): Promise<number> {
  await command("DEL", keyOf(key));
  return 0;
}

export async function read(key: string): Promise<number> {
  return Number((await command("GET", keyOf(key))) ?? 0);
}
