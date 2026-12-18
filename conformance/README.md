# Suíte de conformidade

Cada pasta em `cases/` é um caso independente da linguagem da implementação:

| Arquivo | Conteúdo |
|---|---|
| `repo/` | instância de exemplo (o comando roda dentro dela) |
| `case.json` | `args` e `exit_code` esperado |
| `expected.json` | chaves da saída JSON que precisam ser iguais |

A saída é comparada por chave presente em `expected.json`. O campo `message` dos diagnósticos é ignorado (depende do idioma). A ordem é: `path`, `code`, `unit`.

Para rodar contra esta implementação: `go test ./...`.
Contra outra implementação: defina `ARCH_LOD_BIN` com o caminho do binário.

## Códigos de diagnóstico (M0)

| Código | Quando |
|---|---|
| `blueprint_missing` | não há `blueprint.json` |
| `file_unreadable` | arquivo ou pasta não pôde ser lido |
| `json_invalid` | JSON malformado |
| `schema_invalid` | não atende ao schema (um por arquivo) |
| `marker_invalid` | regex de marcador não compila ou falta grupo nomeado |
| `manifest_missing` | pasta de unidade sem `manifest.json` |
| `manifest_misplaced` | manifesto onde não cabe uma unidade daquele tipo |
| `id_kind_mismatch` | id não começa com o tipo |
| `id_duplicate` | id repetido (apontado na segunda pasta, em ordem lexical) |
| `rule_id_duplicate` | id de regra repetido |
| `reference_unknown` | referência a algo que não existe |
| `reference_kind_invalid` | referência a um tipo não permitido |
| `member_outside` | membro de um domínio fora da pasta dele |
| `dependency_cycle` | ciclo de dependências (apontado no menor id do ciclo) |
| `state_id_mismatch` | `state.json` de outra unidade |

## Códigos acrescentados no M2

| Código | Quando |
|---|---|
| `tag_orphan` | a tag cita uma regra que não existe |
| `tag_rev_mismatch` | a `rev` da tag difere da `rev` da regra (um por tag) |
| `header_mismatch` | o cabeçalho cita uma engine diferente da pasta |
| `boundary_violation` | núcleo depende de satélite |
| `satellite_undeclared` | aviso: satélite sem manifesto |
| `catalog_no_initial` | catálogo com estados e sem inicial |
| `catalog_pair_undeclared` | par estado × evento sem transição declarada |
| `catalog_state_unreachable` | estado que nenhuma transição permitida alcança |
| `catalog_dead_end` | estado não final sem transição permitida |

## Build (M3)

Cada achado da build traz `phase` e `level`. Sai com 1 só quando algum achado tem nível `block`.

| Código | Fase | Quando |
|---|---|---|
| `state_version_mismatch` | state | versão aprovada difere da do manifesto |
| `lock_outdated` | state | versão no lock difere da do manifesto |
| `lock_unknown_unit` | state | o lock cita unidade inexistente |
| `weight_rules_per_node`, `weight_nodes_per_domain`, `weight_fan_in`, `weight_fan_out` | weight | acima do limite declarado |
| `weight_extreme` | weight | acima de `limits.extreme` (nível `block` por padrão) |
| `test_failed` | executable | um teste falhou |
| `adapter_error` | executable | o adaptador não respondeu como o protocolo pede |

### Protocolo de adaptador (versão 1)

O comando está em `adapter` no manifesto da engine e roda na pasta dela. Recebe uma linha na entrada padrão, `{"protocol":1,"action":"test","unit":"engine.x"}`, e devolve um JSON: `{"protocol":1,"skipped":"motivo opcional","tests":[{"id":"...","status":"passed|failed|skipped","reason":"..."}]}`.

## Geradores (M4)

| Código | Quando |
|---|---|
| `event_untested` | id de transição ou limite sem cenário (um por id) |
| `scenarios_outdated` | cenários gerados de um catálogo ou schema anterior |

## Trail (M5)

`log` devolve o registro gravado. `volatile: true` em `case.json` dispensa a comparação entre duas execuções (há identificador e horário).

## Versionamento (M6)

| Código | Quando |
|---|---|
| `rule_rev_stale` | o texto da regra mudou desde o lock e a `rev` não subiu (nem há correção editorial) |
| `version_bump_insufficient` | a versão está abaixo da sugerida (minor ou major) |
| `compat_expired` | aviso: janela de compatibilidade vencida |

`overlay/`, se existir, sobrescreve arquivos depois do `setup`, simulando uma mudança.

## Governança (M7)

| Código | Quando |
|---|---|
| `decision_missing` | proposta aprovada ou rejeitada sem linha em `governance/decisions/decisions.jsonl` |
| `decision_uncommunicated` | aviso: decisão da IA mestre ainda não comunicada |

## Mutação e relatório (M8)

| Código | Quando |
|---|---|
| `mutant_survived` | alterar o código de um invariante não fez nenhum teste falhar |
| `mutation_missing` | testes passam, mas o invariante não recebeu mutação |

Pedido `mutate`: `{"protocol":1,"action":"mutate","unit":"engine.x","rules":[{"id":"r","locations":[{"file":"src/a","line":3}]}]}`. Resposta: `{"protocol":1,"mutants":[{"rule":"r","id":"...","status":"killed|survived|skipped"}]}`.

## Campos de `case.json` (a partir do M1)

`setup` lista comandos que preparam a pasta antes do comando avaliado. `files` lista arquivos que precisam existir depois. `repo/` é opcional (ausente = pasta vazia), e todo caso roda numa cópia.
