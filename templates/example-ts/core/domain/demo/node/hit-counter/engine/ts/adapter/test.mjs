// Adaptador para o arch-lod (protocolo 1): roda tests/ com o executor do Node
// ("test") ou altera o código das regras numa cópia e confere se algum teste
// percebe ("mutate"). Devolve um único JSON na saída padrão.
import { cpSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, join, resolve } from "node:path";
import { run } from "node:test";

// Trocas simples; cada uma que casar no trecho de uma regra vira um mutante.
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

// O código original nunca é tocado: cada mutante roda numa cópia do node.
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
    return { status: "skipped", reason: tests[0]?.reason ?? "nenhum teste" };
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

async function mutate(rules) {
  const mutants = [];
  for (const rule of rules) {
    for (const { file, line } of rule.locations) {
      const lines = readFileSync(file, "utf8").split("\n");
      // O trecho de uma regra vai da tag até o fim da função seguinte.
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
  answer({ skipped: `Node ${process.versions.node} não executa TypeScript; é preciso 22.18 ou mais novo` });
} else if (request.action === "mutate") {
  answer({ mutants: await mutate(request.rules ?? []) });
} else if (request.action === "test") {
  const tests = await runTests(process.cwd());
  answer(tests.length === 0 ? { skipped: "nenhum arquivo de teste" } : { tests });
} else {
  answer({ skipped: `ação desconhecida: ${request.action}` });
}
