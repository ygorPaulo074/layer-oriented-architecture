// Trail recording module for Node 20+ (no dependencies). It ships to production
// and writes the same hash-chained records as `arch-lod log`.
//
//   import { readFileSync } from "node:fs";
//   import { open } from "./trail.mjs";
//   const config = JSON.parse(readFileSync("version.json", "utf8")); // or blueprint.json
//   const trail = open({ root: "trail", environment: "production", unit: "engine.charge.ts", config });
//   trail.record({ type: "execution", rules: ["node.charge.007@3"], input, output });
//   trail.metric("charge", 42);
//
// The profile named like the environment decides the detail: "audit" masks every
// value of input and output except the keys in `visible`; windows "on_demand"
// discards metrics unless `windows: true`. An unknown environment gets the
// strict settings. `data` is never masked: do not put sensitive values there.
import { createHash, randomUUID } from "node:crypto";
import { closeSync, fstatSync, mkdirSync, openSync, readSync, rmSync, statSync, writeSync } from "node:fs";
import { dirname, join } from "node:path";

const safeName = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;
const types = ["execution", "error", "event", "metric", "build", "agent"];

// Compact JSON with keys sorted by bytes: what the hash is computed on.
function canonical(value) {
  if (Array.isArray(value)) return `[${value.map(canonical).join(",")}]`;
  if (value !== null && typeof value === "object") {
    const keys = Object.keys(value).sort((a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b)));
    return `{${keys.map((key) => `${canonical(key)}:${canonical(value[key])}`).join(",")}}`;
  }
  const text = JSON.stringify(typeof value === "string" ? value.toWellFormed() : value);
  return text.replace(/[<>&\u2028\u2029]/g, (c) => `\\u${c.charCodeAt(0).toString(16).padStart(4, "0")}`);
}

function mask(value, visible) {
  if (Array.isArray(value)) return value.map((item) => mask(item, visible));
  if (value !== null && typeof value === "object") {
    return Object.fromEntries(Object.entries(value).map(([key, item]) => [key, visible.includes(key) ? item : mask(item, visible)]));
  }
  return "***";
}

// Reads only the end of the file: a day of records may be large.
function lastLine(fd) {
  const { size } = fstatSync(fd);
  for (let length = Math.min(size, 65536); length > 0; length = Math.min(size, length * 4)) {
    const buffer = Buffer.alloc(length);
    readSync(fd, buffer, 0, length, size - length);
    const ended = buffer[length - 1] === 10;
    const end = ended ? length - 1 : length;
    const start = end > 0 ? buffer.lastIndexOf(10, end - 1) : -1;
    if (start >= 0 || length === size) return { text: buffer.toString("utf8", start + 1, end), ended };
  }
  return { text: "", ended: true };
}

// The same guard file as the command, so both can write to one trail.
function locked(name, action) {
  const guard = `${name}.lock`;
  const deadline = Date.now() + 10_000;
  for (;;) {
    try {
      closeSync(openSync(guard, "wx"));
      break;
    } catch (error) {
      try {
        if (Date.now() - statSync(guard).mtimeMs > 60_000) rmSync(guard, { force: true });
      } catch {
        // released meanwhile
      }
      if (Date.now() > deadline) throw error;
      Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 5);
    }
  }
  try {
    return action();
  } finally {
    rmSync(guard, { force: true });
  }
}

function append(name, record) {
  mkdirSync(dirname(name), { recursive: true });
  locked(name, () => {
    const fd = openSync(name, "a+");
    try {
      const last = lastLine(fd);
      record.prev = "";
      try {
        record.prev = JSON.parse(last.text).hash ?? "";
      } catch {
        // a damaged last line stays visible as a break of the chain
      }
      record.hash = createHash("sha256").update(canonical(record)).digest("hex");
      writeSync(fd, `${last.ended ? "" : "\n"}${canonical(record)}\n`);
    } finally {
      closeSync(fd);
    }
  });
}

export function open({ root = "trail", environment, unit, config = {}, visible = ["error"], windows = false }) {
  if (!safeName.test(environment) || !safeName.test(unit) || environment === "agents" || environment === "module") {
    throw new Error(`environment and unit must be simple names: ${environment}, ${unit}`);
  }
  const profile = config.profiles?.[environment] ?? {};
  const full = profile.trail_detail === "full";
  const measuring = windows || profile.windows === "enabled";
  const versions = {};
  if (config.units?.[unit]) versions.engine = config.units[unit];
  if (config.lock) versions.lock = config.lock;

  function write(kind, fields) {
    if (!types.includes(fields.type)) throw new Error(`unknown record type: ${fields.type}`);
    const ts = new Date().toISOString();
    const { type, trace, duration_ms, rules, events, input, output, corrects, data = {} } = fields;
    // Going through JSON drops undefined values and applies toJSON.
    const record = JSON.parse(JSON.stringify({
      schema: "trail/1.0", class: kind, type, id: randomUUID(), trace, ts, duration_ms, environment, unit, rules, events, corrects, data,
      versions: Object.keys(versions).length > 0 ? versions : undefined,
      input: full || input === undefined ? input : mask(JSON.parse(JSON.stringify(input)), visible),
      output: full || output === undefined ? output : mask(JSON.parse(JSON.stringify(output)), visible),
    }));
    const file = kind === "performance" ? `${type}.performance.jsonl` : `${type}.jsonl`;
    append(join(root, environment, unit, ts.slice(0, 10), file), record);
    return record;
  }
  return {
    record: (fields) => write("audit", fields),
    metric: (name, ms) => (measuring ? write("performance", { type: "metric", data: { name, ms } }) : undefined),
  };
}
