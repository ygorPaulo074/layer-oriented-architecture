# Decisões

Registro só de acréscimo: para corrigir, escreva uma entrada nova citando a anterior.

## 2026-12-18 — M0

**D01. Nome da ferramenta: `arch-lod`.** Decidido pelo dev. Fica em `internal/meta` (constante `CommandName`). Os dois documentos foram atualizados.

**D02. Comando `arch-lod check [pasta] [--json]`.** A especificação não nomeia um comando para só ler e validar, e a conformidade precisa de um. Descartado: validar apenas por testes internos, que outra implementação não poderia reutilizar. Sai com 0 (válido), 1 (inválido) ou 2 (uso errado). Os níveis `record`/`warn`/`block` entram com a build (M3).

**D03. Chaves JSON em `snake_case`,** como `verified_against_real` e `file_header` da especificação. Todo arquivo tem `schema_version`.

**D04. Formato do manifesto.** A especificação não o detalha. Campos: `id`, `kind`, `purpose`, `version`, `rules`, `catalog`, `uses`, `members`, `concern`, `language`, `shipped`, `verified_against_real`. `verification` é a "forma executável" da regra e `catalog` é o catálogo de eventos.

**D05. `uses` é a origem das dependências.** Só aponta para `node`, `flow` ou `external`. `engine` não declara `uses`, para não haver ciclo escondido entre nodes; dependências vindas de tags entram no M2. Contenção vem da pasta e `members` é declarado.

**D06. `state.json` ausente vale como `draft`.** Descartado: exigir o arquivo, o que impediria o dev de criar uma unidade só com o manifesto.

**D07. `revision` não é escrita no manifesto** (a especificação diz que a build a calcula).

**D08. Camadas fixas.** O schema exige as quatro, na ordem da especificação; `governance` é livre.

**D09. Checagens de catálogo adiadas.** O M0 confere só referências. Pares estado × evento, inalcançáveis e becos sem saída são do M2.

**D10. Biblioteca de JSON Schema:** `github.com/santhosh-tekuri/jsonschema/v6`. Descartado: validador próprio.

## Pendente de decisão antes do M2

**Formato de `rev` na tag.** A seção 4.1 diz que a revisão é um hash calculado pela build; o exemplo da seção 7 usa `(?<rev>\d+)`, só dígitos. As duas coisas não combinam. O M0 não depende disso (a regex é configurável). Opções: `rev` ser um número sequencial dado pela ferramenta, com o hash só para detectar mudança; ou `rev` ser o hash curto.
