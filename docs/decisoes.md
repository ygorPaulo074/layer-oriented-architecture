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

## 2026-12-18 — M1

**D11. Build mínima.** O pronto do M1 exige `arch-lod build`, mas a build é do M3. Há só as fases de estado e estrutural; peso e executável saem como `not_implemented`. Contrato quebrado sai com código 1. Rever junto com os níveis no M3.

**D12. "Última versão" é a do binário em uso.** O `init` não usa rede; buscar a mais recente fica para o wrapper (M9).

**D13. Reexecutar o `init` com `blueprint.json` presente não muda nada.** Arquivos que já existiam nunca são sobrescritos; a exceção é o `.gitignore`, que só recebe ao final as linhas que faltam.

**D14. `git init` só quando a pasta não está dentro de um repositório.** O `init` não faz commit.

**D15. Modelo de repositório não é perguntado.** Só existe o único; monorepo e multi-repo ficam para depois.

**D16. `subjects` adicionado ao schema do blueprint,** para guardar a resposta "assuntos".

**D17. Políticas nascem como orientação,** porque a build ainda não verifica nenhuma.

**D18. Cenários do exemplo são escritos à mão** (`origin: manual`). A geração é do M4, que também traz o `SPECS.md`.

**D19. Redis do exemplo sem unidade própria.** É um `docker-compose.yml` dentro da engine, não um externo com contrato e fake. O endereço vem de `REDIS_URL`; sem ela, porta 6379 local. O exemplo usa um cliente próprio, sem dependências, e exige Node 22.18 ou mais novo.

## 2026-12-18 — Decisão do dev sobre `rev` (resolve a pendência anterior)

**D20. `rev` é um número sequencial,** começando em 1, dado pela ferramenta. O hash do texto serve só para detectar que a regra mudou. Correção `editorial` não sobe o número. Descartado: usar o hash como `rev`. Substitui a D07 no que toca ao número: o M2 acrescenta o campo à regra do manifesto.

## 2026-12-18 — M2

**D21. Regra sem `rev` está na 1.** A tag precisa citar exatamente a `rev` atual; maior ou menor gera `tag_rev_mismatch`.

**D22. Toda ligação é `weak`.** A força `strong` exige evidência de cobertura, que depende de um adaptador de linguagem ainda inexistente. Descartado: inventar agora o protocolo do adaptador.

**D23. Onde o varredor procura:** `core/` e `periphery/externals/`, fora manifestos, estados, `SPECS.md`, binários e dependências. A regex vale em qualquer linha, sem saber o que é comentário.

**D24. Catálogo.** "Inalcançável" considera só transições permitidas. "Beco sem saída" é estado não final sem nenhuma transição permitida (um laço em si mesmo conta como saída).

**D25. Comando `arch-lod trace [pasta] [--json | --oft]`.** `--oft` exporta specobject e é experimental.

**D26. Fronteira pelo contrato.** A violação é detectada em `uses`. Importações no código não são analisadas.

## 2026-12-18 — M3

**D27. A build segue os níveis; substitui a D11.** Com o padrão `record`, contrato quebrado e teste falhando são registrados e a build sai com 0. Só `block` reprova. Exceção: `blueprint.json` ausente ou ilegível, porque não há o que verificar. `check` continua estrito (D02).

**D28. Teste corrigido:** `TestBrokenContractFails` exigia reprovação com o nível padrão, o que contraria a seção 5.4. Virou `TestRecordIsTheDefaultAndNeverBlocks` e `TestBrokenBlueprintCannotPass`.

**D29. Caso `build-weight` corrigido antes de entrar no repositório:** o esperado esquecia que o limite extremo também vale para nodes por domínio.

**D30. Escolha do nível.** `levels.areas` é lido em ordem e a última entrada que casa vence. `check` aceita um código ou o nome de uma fase; `area` aceita `*` e `**`.

**D31. Limite extremo.** Um único número, aplicado às quatro medidas, e `block` por padrão (seção 5.1: "só bloqueia acima de um limite extremo"). Sem `limits` no blueprint não há checagem de peso; o `init` não inventa valores. A sugestão de fundir unidades pequenas não foi feita.

**D32. Fail-fast** pula peso e execução depois de um bloqueio. Estado e estrutura são lidos juntos e sempre aparecem. `build.fail_fast` e `build.disabled_phases` configuram.

**D33. Adaptador de testes** declarado em `adapter` no manifesto da engine (protocolo no `conformance/README.md`). Sem adaptador, ou sem o programa, os testes são ignorados com o motivo. Tempo limite: 120 s (`build.test_timeout_seconds`). O exemplo traz um adaptador para o executor do Node.

**D34. A build executa os comandos que o repositório declara,** como qualquer executor de testes. Rodar a build num repositório desconhecido roda código dele.

**D35. Perfis** não entram na build: as fases são as mesmas em qualquer ambiente.

## 2026-12-18 — M4

**D36. Verificador de determinismo corrigido:** rodava o comando duas vezes na mesma pasta, o que não vale para comandos que gravam. Agora compara duas cópias novas, saída e arquivos.

**D37. Comandos** `arch-lod specs`, `arch-lod digest` e `arch-lod test generate`. O `init` já gera os cenários; `SPECS.md` fica para o dev pedir.

**D38. Cenários gerados** ficam em `tests/scenarios/generated.json` do node, com `origin`, hash da fonte e do conteúdo. Os escritos à mão do exemplo passaram a `manual.json`. Arquivo gerado e editado à mão é mantido; `SPECS.md` e `DIGEST.md` sem o marcador de gerado nunca são sobrescritos.

**D39. O que se gera:** um cenário por transição (com o caminho até o estado) e por limite, mais bordas do `data/schema.json` (mínimo, máximo, comprimento, enum, obrigatórios). Valores de resultado não são inventados.

**D40. Teste ligado a um evento** é o `covers` de um cenário em `tests/scenarios/`. Só a `build` cobra, não o `check`.

**D41. `DIGEST.md` parcial:** versões, contagens e erros agrupados. O resto depende do M5 e do M7 e aparece como indisponível.

## 2026-12-18 — M5

**D42. Comandos** `arch-lod log` e `arch-lod trail summarize`. A `build` anota um registro `build` com as fases e uma assinatura por falha (seção 9.2). Falhar em anotar não muda o resultado da build. Substitui, para a linha de comando, o "a build não grava nada".

**D43. Identidade.** Vem de `--agent` ou `ARCH_LOD_AGENT` e é carimbada como `declared`, `undeclared` ou `unknown`. É autodeclarada: a identidade forte é a da plataforma (seção 9.3). Nada é recusado por identidade.

**D44. Desempenho em arquivo próprio** (`<tipo>.performance.jsonl`), para poder expirar sem tocar os de auditoria.

**D45. Janelas** de 5 min a cada 30 s por padrão, alinhadas ao intervalo. `summarize` só resume janelas fechadas e não repete resumo. Percentil pelo posto mais próximo.

**D46. Nada apaga a trail.** A expiração dos registros de desempenho não foi implementada: apagar é irreversível e a especificação não diz o prazo.

**D47. Só o destino `folder`.** `database` e `collector` geram aviso; se forem os únicos, `log` falha.

**D48. Sem detecção de alteração na trail.** Proposta uma verificação contra o git (`trail_rewritten`); o dev preferiu seguir as instruções atuais. A limitação fica: a ferramenta só acrescenta, mas não percebe se outro programa alterar os arquivos.

## 2026-12-18 — M6

**D49. A base de comparação é o `lock.json`,** que passa a guardar o retrato de cada unidade. Lock sem retrato não gera sugestão.

**D50. Comandos** `arch-lod classify` (sugestão), `arch-lod lock` (integração; único que grava o lock) e `arch-lod rule revise <id>`, que soma 1 à `rev` mudando só esses bytes do manifesto.

**D51. A `rev` é subida por comando,** não sozinha: a build acusa `rule_rev_stale` quando o texto muda e a `rev` não.

**D52. Classificação.** Só `minor` e `major` cobram versão (`version_bump_insufficient`); `patch` é informado. Propósito e dependências: patch. Limite novo: minor. Mudança no `data/schema.json`: major. Estado, evento ou transição nova: major, ou minor se todos os consumidores declararem `tolerates_new_states`.

**D53. Correção editorial** exige `--reason` e `--by`, fica em `governance/decisions/editorial.jsonl` e vale para aquele texto exato.

**D54. Janela de compatibilidade** é `compat: [{version, until}]` no manifesto. Vencida, gera aviso. É o único ponto da build que olha o relógio.

## 2026-12-18 — M7

**D55. Comandos** `rule new`, `proposal new|list|apply|reject`, `decision list|ack|communicated|revert`, `approve`, `changelog add`, `diary add`. Ids: `r.<unidade>.<n>`, `p<n>`, `d<n>`, `c<n>`.

**D56. Proposta** traz os arquivos completos (`files`). Não pode escrever em trail, decisões, propostas, `.git` nem fora do projeto. A linha de decisão é gravada antes de aplicar.

**D57. `approve`** é o comando de aprovação da seção 4.3. Gera decisão `baseline`, sem proposta; `proposal` só é obrigatório em aprovação e rejeição.

**D58. `--by` é texto livre.** A ferramenta não confirma a identidade de quem decide; o campo `approver` do blueprint é orientação.

**D59. Reverter** cria decisão nova; não desfaz arquivos.

**D60. Changelog e diário** ficam em `trail/agents/<agente>/`, fora do formato dos registros da trail.

## 2026-12-18 — M8

**D61. Mutação é a fase `mutation`,** depois da execução. Só roda nas engines cujos testes passaram. O núcleo manda as tags de `src/` das regras invariantes; o adaptador altera uma cópia. Os casos de conformidade ganharam a fase.

**D62. Comando `arch-lod report`,** em `dist/report.html`. Executa a build para montar a página e sai com 0 mesmo com a build bloqueada.

## 2026-12-18 — M9

**D63. Wrapper em três arquivos** (`arch-lod`, `arch-lod.cmd`, `arch-lod.ps1`), criados pelo `init` e pelo `upgrade`, sem sobrescrever.

**D64. Download** das releases do GitHub do projeto, com `SHA256SUMS` conferido; cache em `ARCH_LOD_HOME`, `~/.cache/arch-lod` ou `%LOCALAPPDATA%\arch-lod`. A base pode ser trocada por `ARCH_LOD_DOWNLOAD_BASE`.

**D65. "Última por padrão"** é resolvida no `init` e no `upgrade` (a versão da ferramenta em uso); o wrapper só baixa a versão fixada.

**D66. `vendor`** copia o binário em execução para `.arch-lod/bin/`, só para o sistema atual.

**D67. `upgrade` sem migrações:** ainda só existe `schema_version` 1.

## 2026-12-18 — M10

**D68. `ui`** é o `blueprint.json` num campo de texto, com validação por schema; sem formulário por opção. Só `127.0.0.1`, com token na URL. Salvar grava um registro `event` na trail.

**D69. `mcp`** oferece uma ferramenta por comando, com `args` livres, numa pasta fixada ao iniciar. Ficam de fora `init`, `approve`, `lock`, `vendor`, `upgrade` e `ui`. `--out` é recusado.

## 2026-12-18 — Fase semântica

**D70. Especificação nova é a fonte:** `ARCHITECTURE.md`. A §7.4 passou a dizer que teste que não passa é relatado como `failed`; o comportamento não mudou.

**D71. Só o `build` chama a IA.** `report`, `ui` e a build sem gravador reaproveitam vereditos da trail. Cada veredito é gravado na hora (registro `event`, `kind: semantic_verdict`).

**D72. Orçamento em dinheiro** (há `currency` na §7.5): soma o custo informado pelo adaptador; chamada sem custo conta 1.

**D73. `semantic.adapter`** é o comando do adaptador (a especificação não nomeia o campo). O `init` só entrega o adaptador `client` (Claude Code).

**D74. Sem veredito válido, a fase é `skipped`,** nunca `passed`.
