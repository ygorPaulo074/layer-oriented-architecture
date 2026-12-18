// Adaptador de testes para o arch-lod (protocolo 1): roda tests/ com o
// executor do Node e devolve um único JSON na saída padrão.
import { readdirSync } from "node:fs";
import { join } from "node:path";
import { run } from "node:test";

function answer(extra) {
  console.log(JSON.stringify({ protocol: 1, tests: [], ...extra }));
}

const [major, minor] = process.versions.node.split(".").map(Number);
const files = readdirSync("tests", { recursive: true })
  .filter((file) => file.endsWith(".test.ts"))
  .sort()
  .map((file) => join(process.cwd(), "tests", file));

if (major < 22 || (major === 22 && minor < 18)) {
  answer({ skipped: `Node ${process.versions.node} não executa TypeScript; é preciso 22.18 ou mais novo` });
} else if (files.length === 0) {
  answer({ skipped: "nenhum arquivo de teste" });
} else {
  const tests = [];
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
  answer({ tests });
}
