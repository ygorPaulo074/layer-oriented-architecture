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

## M1 — `arch-lod init` com exemplo: pronto, com ressalvas (2026-12-18)

**O que ficou pronto**
- `arch-lod init [pasta] [--yes] [--json]`: oito perguntas com padrão, sem sobrescrever nada, com `.gitignore` e `git init`.
- Exemplo `hit-counter` em TypeScript.
- `arch-lod detect` (linguagens e infraestrutura como código).
- `arch-lod build` mínima (ver D11).
- Conformidade: caso `init-yes`.

**Verificado:** `init --yes` seguido de `build` passa; testes do exemplo passam contra um Redis simulado e são ignorados com o motivo quando não há Redis.

**Não verificado**
- Exemplo contra um Redis real e o `docker-compose.yml` (Docker estava desligado).
- Assistente digitado num terminal de verdade (testado com entrada simulada).
- Node ausente ou antigo: a build ainda não executa testes, então "ignorado com motivo" só vale dentro do teste (M3).
- Linux e macOS.

**Fora deste marco:** wrapper `arch-lod` dentro do projeto gerado (M9), `lock.json` (integração), detecção do tipo de banco (não validada).

### Verificação adicional do M1 (2026-12-18, substitui parte do "não verificado" acima)
- Exemplo testado contra um Redis real, subido com o `docker-compose.yml` no Ubuntu (WSL2), com os testes rodando no Node do Windows: 3 cenários passam e não sobram chaves.
- Testes Go passam no Linux (Ubuntu no WSL2).
- Continuam não verificados: assistente digitado num terminal, macOS, e o exemplo rodando inteiramente no Linux.
