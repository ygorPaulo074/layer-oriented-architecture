# Ressalvas × especificação nova (ARCHITECTURE.md, Draft 0.1, 2026-12-18)

Comparação feita lendo a especificação e conferindo schemas e código. Onde diz "não existe", procurei no código e não achei; não testei cada item em execução.

## Resumo

A ferramenta foi construída sobre o `ARQUITETURA.md` antigo. Ela **não está conforme** com a especificação nova. O exemplo de `blueprint.json` do Apêndice A é recusado pelo `check`.

## 1. Ressalvas que viraram descumprimento de um MUST ou mudança obrigatória

| Ressalva | O que a nova diz | Situação |
|---|---|---|
| Edição da trail não é impedida nem detectada | §12.1: cadeia de hash, checkpoints no `lock.json`, verificação na fase 0; quebra **sempre bloqueia**, sem nível configurável | Nada existe. Você tinha optado por não adicionar; a nova exige |
| A build grava na trail e gera mudanças no git | §12.1: `trail/<env>/**` **MUST NOT** ser versionado; `init` ignora no `.gitignore` | Descumprido: o `.gitignore` gerado não inclui a trail |
| Verificação por diff e teto de tentativas não existem | §11.1: políticas 1–7 e 9 são impostas; §11.3 | Todas as políticas nascem como orientação |
| Sem "aceite" para externo `never` | §13.1: exige aceite explícito | Não existe |
| `conflict` nunca determinado | §6.3: saúde `conflicting` | Não existe |
| Sem sugestão de divisão ou fusão | §7.2: sugerir acima do limite; violação acima de limite × `extreme_factor` | Só há `extreme` como número absoluto |

## 2. Ressalvas que a nova especificação resolve ou confirma

- **Mudança de schema de dados é major** (D52): confirmada em §10.5. O plano de migração testado continua sem conferência.
- **Ligações "fracas" sem cobertura:** é o comportamento pedido em §9.2.
- **Reverter não restaura arquivos:** §11.4 só exige uma decisão nova.
- **`adopt` e várias instâncias:** fase posterior (§16.6) e `MAY` (§5.1).
- **Padrão `record`:** mantido (§1.5). Porém §7.4 diz que teste falhando **não é reação** e é sempre relatado como falha. Hoje o teste aparece como `failed`, mas a build sai com 0 e "aprovada". A especificação não diz o código de saída: **decisão sua**.

## 3. Ressalvas que continuam iguais

- A build executa comandos do repositório.
- Nenhuma release publicada; binários sem assinatura.
- Checagem de fronteiras só olha `uses`.
- Destinos banco e coletor, expiração de performance e módulo de trail não existem (§12, §14).
- Mutação do exemplo com só quatro trocas.
- Sem tags git de release (§10.4).
- DIGEST sem "mudanças desde o período anterior" (§12).
- `init` não pergunta o modelo de repositório (§16.4).
- `mutant_survived`, `mcp` e `ui` sem caso de conformidade.
- `mcp` sem cliente real; `ui` sem navegador; `init` interativo nunca executado.

## 4. Lacunas novas, que não estavam nas ressalvas

### Formatos incompatíveis

| Item | Nova especificação | Ferramenta hoje |
|---|---|---|
| Camadas | `author` + `approval` (§4.1) | `governance` |
| Níveis de reação | `reactions.default` / `overrides[scope]` (§7.4) | `levels.default` / `areas[area, check]` |
| Regra | `executable {form, ref}`, `revision`; sem forma ou `ref` = `unverified` (§6.1) | `verification` (lista), sem `ref` |
| Agentes | `propose_only` (§11.2) | recusado pelo schema |
| Limites | `extreme_factor` | `extreme` |
| Ferramentas | `tooling` (§13.3) | `bonus` |
| Trail | registro com `prev`/`hash`; `classes`, `windows` | outro formato |
| Decisão | exemplo com `outcome`, `dec.0042`, `master-ai` | `decision`, `d1`, `master_ai` |
| Versão | `arch_version` (Apêndice A) | `tool_version` |

O Apêndice B é apresentado como exemplo, então os formatos de decisão e de trail podem ser ajustados de um lado ou do outro.

### Funções que não existem

- `consult` (§5.4)
- `package` com lista de permissão e `version.json` (§14)
- `arch-lod mcp config --client` (§13.4)
- Perfis alterando comportamento: detalhe da trail, janelas, satélites (§7.3)
- Lista selecionável de versões no `init` (§16.2)
- ~~Pergunta sobre IA e fase semântica (§7.5)~~: implementada depois desta comparação (D70 a D74)

## 5. Contradições para você decidir

1. **Fase semântica:** resolvido, entrou no escopo.
2. **Rede:** §16.2 pede que o `init` liste as versões publicadas; o `CLAUDE.md` só permite rede no `upgrade` e no wrapper.
3. **Nome do arquivo:** resolvido, `CLAUDE.md` e o guia apontam para `ARCHITECTURE.md`.

## 6. Ressalvas desatualizadas

`RESSALVAS.md` cita "D01 a D69" e a seção "9.3" da especificação antiga; a numeração mudou.

## Ordem sugerida

1. `trail/<env>/` no `.gitignore` (pequeno).
2. Alinhar o `blueprint.json` e o manifesto ao formato novo, **antes da primeira release**, enquanto não há usuários para migrar.
3. Integridade da trail (§12.1).
4. Verificação de conformidade por agente (§11.3).
5. Restante da seção 4.
