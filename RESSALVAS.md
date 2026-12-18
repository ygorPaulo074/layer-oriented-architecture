# Ressalvas — estado em 2026-12-18

M0 a M10 têm código e testes automatizados. Isto é o que **não** está garantido. Detalhes em `docs/progresso.md` e `docs/decisoes.md`.

## Antes de usar, saiba

1. **Com o padrão `record`, a build sai com código 0 mesmo com contrato quebrado ou teste falhando.** Para bloquear numa integração, configure `block`.
2. **A build executa comandos declarados pelo repositório** (adaptadores). Não rode `build` nem `report` em repositório que você não confia. O mesmo vale para `mcp` apontado para ele.
3. **Nenhuma release foi publicada.** O wrapper só baixa depois de rodar `scripts/release.sh` e anexar os arquivos a uma release `v0.1.0`. Se o repositório for privado, o download não funciona. Os binários não são assinados, e a soma de verificação vem do mesmo lugar que o binário.

## Decisões tomadas sem você (revise)

- O formato do `manifest.json`, o comando `check` e os demais nomes de comandos e códigos são invenções minhas (D01 a D69). Mudar depois de haver usuários custa caro.
- Mudança no schema de dados é sempre classificada como major (D52).
- `--by` nas decisões e a identidade do agente são texto declarado: qualquer um pode escrever `dev` (D58).
- `approve` não é oferecido por MCP, mas um agente com terminal consegue chamá-lo.

## Integridade do histórico

- Nada impede nem detecta a edição direta dos arquivos da trail, das decisões ou do changelog. Você optou por não adicionar a verificação contra o git.
- A `build` grava na trail, o que gera mudanças no git a cada execução. Falta decidir se `trail/` deve ser ignorada.
- Só existe o destino pasta (sem banco nem coletor). Registros de performance não expiram.
- Escrita simultânea por vários processos não foi testada.
- Não há módulo de trail para o sistema em execução.

## Limites do que é verificado

- Toda ligação regra → código é "fraca": não há adaptador de cobertura.
- A checagem de fronteiras olha só `uses`, não os imports do código.
- Sem limites declarados, a fase de peso não acusa nada; não há sugestão de fusão.
- O estado de saúde `conflict` nunca é determinado.
- A mutação do exemplo faz só quatro trocas simples; outro invariante sai como `mutation_missing`.
- Plano de migração de dados não é conferido; tags git de release não são criadas.
- Externo com `verified_against_real: never` não exige aceite explícito dos dependentes.
- A verificação por diff da seção 9.3 (áreas do agente, testes enfraquecidos) e o teto de tentativas não existem.
- Reverter uma decisão registra a reversão, mas não restaura arquivos.

## Fase semântica (experimental)

- O adaptador real nunca foi executado contra a IA.
- Sem adaptador para `env`, `keychain` e `local`.

## Partes da especificação que ficaram de fora

- `init` não pergunta o modelo de repositório (só repositório único); não detecta o tipo de banco.
- `workspace.json` e várias instâncias.
- DIGEST sem "mudanças desde o período anterior".
- `upgrade` não tem migrações (só existe `schema_version` 1).
- O exemplo usa Redis sem unidade `external`.
- `adopt` e satélites de IA (fora do escopo).

## Nunca executado

- macOS Intel: o exemplo com Redis (o Homebrew compila do zero e o job foi cancelado).
- Exemplo com Redis no Windows pelo CI (os testes dele são ignorados lá).
- Download do wrapper a partir do GitHub, e por `curl`/`wget` no Linux.
- Assistente interativo do `init` num terminal real.
- `mcp` ligado a um cliente real; `ui` num navegador.
- Exportação para o OpenFastTrace com cadeia órfã em vários níveis e com extensão incomum. O OFT conta tag comentada como cobertura.
- O ganho de tokens do `SPECS.md` é estimativa.

## Conformidade incompleta

- `mutant_survived`, `mcp` e `ui` só têm testes em Go, sem caso em `conformance/`. Outra implementação não consegue conferi-los.

## Do seu ambiente

- Instalei o Go 1.27.5 (winget).
- A seu pedido, parei e removi todos os containers do Docker no Ubuntu, inclusive o `clebim-postgres`. Os volumes ficaram; para recriar, `docker compose up -d` na pasta do projeto sistema-v0.1.
- As imagens `eclipse-temurin:17-jre` e `node:24-alpine` continuam baixadas.
