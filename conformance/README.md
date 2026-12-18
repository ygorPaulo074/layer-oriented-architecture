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

## Campos de `case.json` (a partir do M1)

`setup` lista comandos que preparam a pasta antes do comando avaliado. `files` lista arquivos que precisam existir depois. `repo/` é opcional (ausente = pasta vazia), e todo caso roda numa cópia.
