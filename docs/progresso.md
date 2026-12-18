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

## M2 — Varredor de tags e fase estrutural: pronto (2026-12-18)

**O que ficou pronto**
- Varredor com regex do blueprint; `arch-lod trace` mostra tags e cobertura por regra.
- Checagens de catálogo, fronteira núcleo → satélite e aviso de satélite não declarado. Entram em `check` e `build`.
- Exportação specobject (experimental).
- Conformidade: `tags` (válida e em comentário morto), `tags-broken` (órfã), `boundary`, `catalog-incomplete`.

**Não verificado / não feito**
- Exportação lida pelo OpenFastTrace (ver `validacao.md`).
- "Todo id de evento exige um teste ligado" (seção 4.2) ainda não é checado; fica para a geração de cenários (M4).
- Importação de satélite feita direto no código, sem declarar em `uses`.
- M2 não foi rodado no Linux.

### Verificação adicional do M2 (2026-12-18)
- A exportação specobject foi lida pelo OpenFastTrace 4.12.1, com o resultado esperado nos três casos (ver `validacao.md`).

## M3 — Build fases 0 a 3: pronto (2026-12-18)

**O que ficou pronto**
- Fases estado, estrutural, peso e executável, com saída em texto e JSON e saúde por unidade.
- Níveis `record`/`warn`/`block` por verificação e área.
- Protocolo de adaptador e adaptador de testes do exemplo.
- Conformidade: `build-record`, `build-block`, `build-weight`, `build-lock-outdated`.

**Verificado:** no Windows, o exemplo passa na fase executável contra um Redis simulado, é ignorado com motivo sem Redis, e um defeito proposital aparece como `test_failed`.

**Não verificado / não feito**
- `build` do M3 contra Redis real e no Linux.
- Cobertura por adaptador (ligação `strong`) e mutação (M8).
- Gravação dos achados na trail (M5).
- Saúde "em conflito" não é determinada.
- A conformidade `init-yes` agora executa o Node, se existir, e usa o Redis local se houver um na porta 6379 (chaves com prefixo `arch-lod-demo:`, apagadas no fim).

### Verificação adicional do M3 (2026-12-18, substitui o "não verificado" sobre Redis e Linux)
- Exemplo com `build` contra Redis real no Windows (Node 24) e no Linux (contêiner `node:24-alpine`, projeto montado só para leitura): fase executável passa e não sobram chaves.
- Todos os testes Go passam no Linux (Ubuntu no WSL2).
- No Ubuntu sem Node, os testes do exemplo saem como ignorados com o motivo.
- macOS continua não verificado.

## M4 — Geradores: pronto, com DIGEST parcial (2026-12-18)

**O que ficou pronto**
- `specs`, `digest` e `test generate`; a build acusa evento sem cenário e cenário desatualizado.
- O exemplo executa os cenários gerados.
- Conformidade: `scenarios-missing`, `scenarios-generated`, `scenarios-outdated`, `specs`.

**Verificado:** testes Go no Windows e no Linux; exemplo recém-criado passa na build nos dois, contra Redis real.

**Não verificado / não feito**
- DIGEST: unidades mais lentas, resumos de janela, mudanças desde o período anterior (M5) e decisões (M7). Só testado com registros escritos pelo teste.
- O ganho do `SPECS.md` frente a ler o JSON continua estimativa (seção 17).
- A execução dos cenários de dados depende de cada driver; o exemplo os pula.

## M5 — Trail: pronto para o destino pasta (2026-12-18)

**O que ficou pronto**
- Gravação só de acréscimo, JSON Lines validado por schema, classes `audit` e `performance`, janelas com p50/p95.
- `log`, `trail summarize`; a `build` anota na trail; o DIGEST mostra as operações mais lentas.
- Conformidade: `trail-log`.

**Verificado:** testes no Windows e no Linux, incluindo 50 gravações simultâneas no mesmo arquivo; ciclo `init` → `build` → `log` → `summarize` → `digest` no Windows.

**Não verificado / não feito**
- Gravações simultâneas vindas de processos diferentes.
- Destinos banco e coletor; OpenTelemetry (não validado).
- Expiração dos registros de desempenho.
- "Agentes não escrevem na trail" não é imposto: é a política; o sistema de arquivos permite.
- Módulo de registro da trail para o software em execução (seção 12).

## M6 — Versionamento e lock: pronto, com ressalvas (2026-12-18)

**O que ficou pronto**
- `classify`, `lock`, `rule revise` (com `--editorial`); achados de rev e versão; aviso de janela vencida.
- Conformidade: `version-stale`.

**Verificado:** testes no Windows e no Linux; ciclo lock → mudança de regra → classify → revise no Windows.

**Não verificado / não feito**
- Plano de migração executável para mudança pública de dados (seção 8) não é checado.
- A janela de compatibilidade só avisa; o adaptador da superfície antiga é trabalho do dev.
- Versões de release como tags do git não são criadas pela ferramenta.
- Aprovação em `state.json` (só muda por comando de aprovação) fica para o M7.
- Conformidade sem casos para correção editorial e janela vencida (há testes em Go).

## M7 — Governança: pronto (2026-12-18)

**O que ficou pronto:** os comandos da D55; aviso de decisão da IA mestre não comunicada na build e no DIGEST; conformidade `decision-missing`.

**Verificado:** testes no Windows.

**Não verificado / não feito**
- Que a IA mestre avise no chat é orientação.
- Reverter não restaura arquivos.
- A verificação por diff da seção 9.3 (áreas do agente, testes enfraquecidos, leitura da versão-base em `block`) não existe: os marcos não a citam.
- Teto de tentativas e contador (seção 9.2): só há a assinatura de falha.
- M7 não testado no Linux até a verificação final.

## M8 — Mutação e relatório: pronto (2026-12-18)

**O que ficou pronto:** fase de mutação, adaptador de exemplo com mutação, `report` HTML.

**Verificado:** no exemplo, contra Redis real, o mutante é morto; enfraquecendo o teste, aparece `mutant_survived`.

**Não verificado / não feito**
- O adaptador de exemplo faz só quatro trocas simples; um invariante sem uma delas sai como `mutation_missing`.
- Aparência do relatório não foi conferida num navegador.
- Fase 5 (semântica por IA) fora do escopo.

## M9 — Distribuição: pronto no código; download real não verificado (2026-12-18)

**O que ficou pronto:** wrapper, `vendor`, `upgrade`, `scripts/release.sh`.

**Verificado:** download de um servidor local, soma errada recusada e uso do cache (`sh` e `cmd` no Windows); no Linux, o wrapper com o cache já preenchido.

**Não verificado / não feito**
- Nenhuma release foi publicada: o download do GitHub nunca foi executado.
- Download pelo wrapper no Linux (curl/wget) e tudo no macOS.

## M10 — ui e mcp: pronto (2026-12-18)

**O que ficou pronto:** `arch-lod ui` e `arch-lod mcp`.

**Verificado:** testes no Windows e no Linux; com o binário no Windows, chamadas MCP por pipe e salvamento da `ui` por `curl`.

**Não verificado / não feito**
- `mcp` não foi ligado a um cliente MCP real.
- A `ui` não foi usada num navegador.

## Testes em outros sistemas (2026-12-18, GitHub Actions, commit fe73bb6)

| Máquina | Testes e conformidade | Exemplo com Redis |
|---|---|---|
| Linux x86-64 e arm64 | passou | passou |
| macOS arm64 | passou | passou |
| macOS Intel | passou | não rodou (cancelado) |
| Windows x86-64 e arm64 | passou | ignorado (sem Redis) |

Defeito achado e corrigido: no Windows arm64 o wrapper `sh` pedia o binário x86-64.

## Fase 5, semântica (experimental) (2026-12-18)

**O que ficou pronto:** fase `semantic` (desligada por padrão), escopo, exclusões, orçamento, cache, chave nunca gravada, pergunta no `init`, total no DIGEST, adaptador para o cliente Claude Code.

**Verificado:** testes com adaptador falso, no Windows.

**Não verificado / não feito**
- O adaptador real nunca chamou a IA: formato da resposta, custo e qualidade dos vereditos são desconhecidos.
- Não há adaptador para `env`, `keychain` nem `local`; o `init` não guarda chave no cofre do sistema.
- Só o cliente `claude` é detectado.
