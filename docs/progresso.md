# Progresso

## M0 — Schemas e núcleo de leitura: pronto (2026-12-18)

**O que ficou pronto**
- Schemas em `schemas/`: blueprint, manifest, state, lock, policies, registro da trail, proposta, decisão e entrada de changelog.
- Leitura e validação do `blueprint.json`, manifestos, `state.json`, `lock.json` e `policies.json` (os dois últimos, se existirem).
- Grafo derivado (contém, membro, usa) com detecção de ciclos.
- Comando `arch-lod check [pasta] [--json]`.
- Conformidade: `valid`, `invalid`, `invalid-structure`, `no-blueprint`.
- Testado com Go 1.27.5 no Windows, no processo e contra o binário compilado.

**Decidido sem o dev:** ver `decisoes.md` (D02 a D10).

**Não verificado**
- Linux e macOS.
- Os schemas de lock, policies, trail, proposta, decisão e changelog só têm testes pequenos; nenhum comando os produz ainda.
- Não há schema para `workspace.json` (múltiplas instâncias, parte não validada da especificação).
- Não há casos de conformidade para `lock.json` e `policies.json`.

**Próximo:** M1, `arch-lod init` com o exemplo. Antes do M2, decidir o formato de `rev` (ver `decisoes.md`).
