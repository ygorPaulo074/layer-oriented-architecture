// Adapter for arch-lod (protocol 1): runs tests/ with the Node test runner
// ("test") or changes the code of the rules in a copy and checks that some test
// notices ("mutate"). Returns a single JSON on standard output.
import { cpSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, join, resolve } from "node:path";
import { run } from "node:test";

// Simple swaps; each one that matches inside a rule's section becomes a mutant.
const mutations = [
  [/return 0;/, "return -1;"],
  [/"INCR"/, '"DECR"'],
  [/ >= /, " < "],
  [/ === /, " !== "],
];

function answer(extra) {
  console.log(JSON.stringify({ protocol: 1, tests: [], ...extra }));
}

async function runTests(engine) {
  const directory = join(engine, "tests");
  const files = readdirSync(directory, { recursive: true })
    .filter((file) => file.endsWith(".test.ts"))
    .sort()
    .map((file) => join(directory, file));
  const tests = [];
  if (files.length === 0) return tests;
  for await (const { type, data } of run({ files })) {
    if (type !== "test:pass" && type !== "test:fail") continue;
    if (data.skip !== undefined) {
      tests.push({ id: data.name, status: "skipped", reason: String(data.skip) });
    } else if (type === "test:pass") {
      tests.push({ id: data.name, status: "passed" });
    } else {
      const error = data.details?.error;
      tests.push({ id: data.name, status: "failed", reason: String(error?.cause?.message ?? error?.message) });
    }
  }
  return tests;
}

// The original code is never touched: each mutant runs in a copy of the node.
async function mutant(file, index, replacement, pattern) {
  const root = mkdtempSync(join(tmpdir(), "arch-lod-mutant-"));
  try {
    const node = resolve("..", "..");
    cpSync(node, root, { recursive: true, filter: (from) => basename(from) !== "node_modules" });
    const engine = join(root, "engine", basename(process.cwd()));
    const target = join(engine, file);
    const lines = readFileSync(target, "utf8").split("\n");
    lines[index] = lines[index].replace(pattern, replacement);
    writeFileSync(target, lines.join("\n"));
    const tests = await runTests(engine);
    if (tests.some((t) => t.status === "failed")) return { status: "killed" };
    if (tests.some((t) => t.status === "passed")) return { status: "survived" };
    return { status: "skipped", reason: tests[0]?.reason ?? "no test" };
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

async function mutate(rules) {
  const mutants = [];
  for (const rule of rules) {
    for (const { file, line } of rule.locations) {
      const lines = readFileSync(file, "utf8").split("\n");
      // The section of a rule goes from the tag to the end of the next function.
      for (let index = line; index < lines.length; index++) {
        for (const [pattern, replacement] of mutations) {
          if (!pattern.test(lines[index])) continue;
          const id = `${file}:${index + 1} ${replacement.trim()}`;
          mutants.push({ rule: rule.id, id, ...(await mutant(file, index, replacement, pattern)) });
        }
        if (lines[index].startsWith("}")) break;
      }
    }
  }
  return mutants;
}

const request = JSON.parse(readFileSync(0, "utf8"));
const [major, minor] = process.versions.node.split(".").map(Number);

if (major < 22 || (major === 22 && minor < 18)) {
  answer({ skipped: `Node ${process.versions.node} does not run TypeScript; 22.18 or newer is required` });
} else if (request.action === "mutate") {
  answer({ mutants: await mutate(request.rules ?? []) });
} else if (request.action === "test") {
  const tests = await runTests(process.cwd());
  answer(tests.length === 0 ? { skipped: "no test file" } : { tests });
} else {
  answer({ skipped: `unknown action: ${request.action}` });
}
