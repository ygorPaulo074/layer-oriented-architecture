# ARQUITETURA — documento único

Nome da arquitetura: **Layer Oriented Development** (desenvolvimento orientado a camadas). O nome da ferramenta e do comando é `arch-lod`.
O registro de eventos, antes chamado `log-lane`, passou a se chamar `trail`.
Estado deste documento: consolidado em 18/12/2026. Itens não testados estão marcados **[NÃO VALIDADO]**.

Como ler: a Parte 0 cabe em uma página. As partes seguintes detalham cada assunto. Leia só até onde precisar.

---

# PARTE 0 — VISÃO GERAL (1 página)

**O que é.** Uma arquitetura de repositório para desenvolver software com várias IAs, inspirada em Spec Driven Development. Nasceu de um problema real: agentes de IA se bloqueavam porque módulos dependiam de outros módulos.

**Objetivos.** Repositório rígido e fácil de inicializar. Tudo se sustenta sozinho. Falhas são fáceis de achar e corrigir. Independe de linguagem. A auditoria é uma descida por camadas.

**Ideia central (fractal).** Toda unidade declara quatro coisas: propósito, contrato, validador e estado.

**As 4 camadas** (da mais abstrata à mais concreta):

| Camada | O que é | Quem governa |
|---|---|---|
| `intent` | o que o sistema quer ser | humano |
| `domain` | domínios e fluxos | humano |
| `node` | contrato de uma capacidade | humano, aprovação reforçada |
| `engine` | implementação (código, infraestrutura) | agentes |

Fora das camadas existem: a **trail** (registro, só acrescenta), a **periferia** (externos e satélites) e os **bônus** (ferramentas que a arquitetura entrega).

**Regra de ouro: o dev é soberano.** Nada bloqueia o dev. Toda proteção tem três níveis, e o dev escolhe: **registrar** (padrão), **avisar** ou **bloquear**. A arquitetura orienta a IA e registra o que aconteceu. Nunca impede o dev de construir o sistema.

**Como funciona o dia a dia.**
1. O dev (ou a IA mestre) escreve ou altera contratos (`intent`, `domain`, `node`).
2. Um script gera `SPECS.md`, a porta de entrada de cada agente, sem gastar tokens de IA.
3. Os agentes implementam as `engine`, dentro das áreas que o dev definiu.
4. A **build** verifica em fases (estado, estrutura, peso, execução, mutação) e produz um relatório.
5. Tudo o que acontece vai para a trail e para o changelog/diário de cada agente.

**Como começar.** `arch-lod init`. Um assistente com padrões completos: se o dev aceitar tudo, sai um projeto com um exemplo em TypeScript que já passa na build.

---

# PARTE 1 — PRINCÍPIOS

1. **Fractal.** Mesma forma em todos os níveis: propósito, contrato, validador, estado.
2. **Autossustentável.** Cada unidade se explica e se verifica sozinha. Um agente deve trabalhar lendo só `SPECS.md` e seus vizinhos públicos.
3. **Sem dependência entre agentes.** Dependências só por contrato público, nunca por internos.
4. **Derivado nunca é desenhado à mão.** O grafo de dependências (um DAG) vem dos manifestos e das tags. Nunca é digitado.
5. **Dev soberano.** Ver Parte 0. Restrições a agentes só existem se o dev as declarar.
6. **Registro confiável.** A única coisa que a arquitetura protege de verdade é a integridade do histórico: a trail é só de acréscimo e nenhum agente a escreve diretamente.
7. **Honestidade sobre o que não se verifica.** O que não é auditável aparece como "não auditável", com o motivo.
8. **Identificadores em inglês** (pastas, chaves JSON, tags). O conteúdo (textos de regras, descrições) pode estar em qualquer idioma.

---

# PARTE 2 — CAMADAS E UNIDADES

## 2.1 Camadas
Lista ordenada em `blueprint.json`:

```json
"layers": [
  {"id": "intent", "governance": "human"},
  {"id": "domain", "governance": "human"},
  {"id": "node",   "governance": "reinforced"},
  {"id": "engine", "governance": "agents"}
]
```
`governance` é uma orientação de quem normalmente altera. Não é bloqueio (ver Parte 9).

## 2.2 Natureza da unidade
- **Folha:** `node` e `engine`. Têm regras e testes próprios.
- **Composta:** `domain` e `flow`. Têm o campo `members`, declarado por um humano.

## 2.3 Ids
Planos e únicos por camada, não derivados do caminho. Exemplos: `node.payment-charge`, `engine.charge.ts`. As regras têm id alocado pela ferramenta (`arch-lod rule new`), nunca pelo agente.

## 2.4 O que cada unidade tem
`manifest.json` (contrato, validado por JSON Schema), `state.json` (baseline aprovado) e `SPECS.md` (gerado, não versionado).

---

# PARTE 3 — ESTRUTURA DO REPOSITÓRIO

```
<instance>/                    uma instância = uma pasta com blueprint.json
  blueprint.json               configuração central
  lock.json                    conjunto coerente de versões (versionado)
  arch-lod                     script wrapper
  governance/
    rulebook/                  policies.json, RULEBOOK.md
    proposals/                 propostas dos agentes
    decisions/                 decisões, só acréscimo
  core/
    intent/
    domain/
      <domínio>/
        node/<nó>/
          manifest.json  state.json  SPECS.md
          tests/scenarios/     gerado, neutro, compartilhado entre engines
          engine/<motor>/
            manifest.json  state.json  SPECS.md
            src/
            tests/{generated,manual}
        flow/<fluxo>/          com testes de ponta a ponta
      platform/                domínio de infraestrutura
  periphery/
    externals/<nome>/          o que o núcleo consome (gateway, e-mail)
    satellites/<nome>/         observadores (analisador de logs)
  trail/
    module/  agents/
  build/                       extensões do projeto
  dist/                        saída de empacotamento (ignorada)
```

Aninhamento: engines e testes ficam dentro do node, o node dentro do domain. A contenção vem do caminho, sem campos `parent` ou `implements`. O agente não navega por pastas: usa o `SPECS.md` e o comando `arch-lod consult`.

Arquivos gerados que **não** são versionados: `SPECS.md`, `DIGEST.md`, `dist/`, caches. O `lock.json` é versionado, mas só é gerado na integração.

---

# PARTE 4 — CONTRATOS: REGRAS, EVENTOS E ESTADO

## 4.1 Regra
Campos: `id`, `text`, `criticality` (`invariant` | `business_rule` | `preference`), `visibility` (`public` | `internal`), `reason` (obrigatório), `events`, forma executável, `rev` (número sequencial a partir de 1, dado pela ferramenta; um hash do texto, calculado pela build, detecta a mudança).

Formas executáveis de uma regra: `property`, `scenarios`, `visual` (captura comparada com baseline) e `human_review` (explicitamente não automatizável).

## 4.2 Catálogo de eventos
- **Estados e transições:** cada transição tem id e `allowed: true|false`.
- **`limits`:** entradas inválidas com o erro esperado.
- Todo id de evento exige um teste ligado.
- **Checagem algorítmica (fase estrutural):** todo par estado × evento declarado, estados inalcançáveis, becos sem saída.

## 4.3 Estado
- `state.json` guarda a baseline aprovada: ciclo de vida (`draft` → `defined` → `implementing` → `approved` → `deprecated`), versão e revisão aprovadas, referência da decisão de aprovação.
- A **saúde** vive na saída da build: não verificado, verificado, desatualizado, em conflito, quebrado.
- `state.json` só muda pelo comando de aprovação.

---

# PARTE 5 — BUILD

## 5.1 Fases (fail-fast, configuráveis)
0. **Estado:** consistência de `state.json` e do lock.
1. **Estrutural:** schemas, ids, catálogo de eventos, fronteiras (nenhum núcleo depende de satélite).
2. **Peso e equilíbrio:** sugere dividir ou fundir unidades. Só bloqueia acima de um limite extremo.
3. **Executável:** roda testes gerados e manuais.
4. **Mutação:** obrigatória para regras `invariant`.
5. **Semântica:** verificação por IA. Adiada e opcional.
6. **Relatório:** opcional, nunca bloqueia.

## 5.2 Limites
Regras por node, nodes por domain, fan-in/fan-out e limite extremo ficam no `blueprint.json`.

## 5.3 Perfis
Só dois: **homologação** e **produção**. Diferem apenas no comportamento em execução (logs, janelas, satélites). **Nunca** diferem nas fases de verificação.

## 5.4 Níveis de reação
Cada verificação tem um nível: `record` (padrão), `warn` ou `block`. O dev escolhe por área.

---

# PARTE 6 — TESTES GERADOS

- **Cenários neutros** (`tests/scenarios/` do node) são gerados de forma determinística a partir de transições, limites e schemas. Todas as engines do node usam os mesmos cenários.
- **Driver e executor** são específicos de cada engine (ex.: Playwright para web, XCUITest para iOS).
- Cada artefato registra `origin` (`generated` | `manual` | `hybrid`) e um hash.
- O gerador é um comando de autoria (`arch-lod test generate`). A build só confere se está atualizado.
- Propriedades com estado (ex.: "a soma dos estornos nunca excede a cobrança") não são geradas: são escritas à mão e ligadas à regra.

---

# PARTE 7 — RASTREABILIDADE

- **Tags** em comentários, lidas por um varredor agnóstico (regex). A sintaxe é configurável em `blueprint.json`:

```json
"markers": {
  "rule": "@rule\\s+(?<id>[\\w.-]+)@(?<rev>\\d+)",
  "infra": "@infra",
  "file_header": "@engine\\s+(?<id>[\\w.-]+)"
}
```
A arquitetura só exige `id` e `rev` como grupos nomeados.
- **Evidência de cobertura:** uma tag em comentário morto não prova nada. A ligação regra→código só é "forte" com evidência de cobertura. Sem adaptador de linguagem, o relatório marca a ligação como **fraca**.
- **Saída compatível com OpenFastTrace (OFT):** o varredor emite o formato specobject. O caminho híbrido (varredor próprio → specobject → OFT) é plausível, **[NÃO VALIDADO]**. Fatos conhecidos do OFT: licença GPL-3.0-only, requer Java 17+, id no formato `tipo~nome~revisão`, sem saída JSON. Testes pendentes: extensão incomum, id com ponto, cadeia de órfãos, cobertura via specobject, comportamento ao subir revisão, hífen em nomes.

---

# PARTE 8 — VERSIONAMENTO E LOCK

- **Semver no node**, mais um hash de revisão por regra.
- **A build sugere** a classificação, e o dev decide (a sugestão fica registrada):
  - interno = patch;
  - acréscimo público = minor;
  - mudança ou remoção pública = major;
  - **acrescentar estado ou transição a um catálogo público = major**, salvo se o consumidor declarar tolerância a estados novos.
- **Correção editorial:** correção de texto de regra pode ser marcada `editorial` (registrada no histórico, com aprovação), para não gerar retrabalho em cascata nos dependentes.
- **Janela de compatibilidade:** um major mantém a superfície antiga (adaptador) por um prazo declarado. A build avisa quando o prazo vence. Evita migração simultânea de todos os dependentes.
- **`lock.json`:** registra o conjunto coerente de versões. Versões de release são tags do git. Gerado só na integração, para evitar conflitos de merge.
- Mudança pública de dados = major com plano de migração executável (teste com dados representativos e reversão).

---

# PARTE 9 — LIVRO DE REGRAS, AGENTES, PROPOSTAS, IA MESTRE

## 9.1 Livro de regras
`governance/rulebook/policies.json` mais `RULEBOOK.md` gerado (curto, lido a cada tarefa). Cada política é **imposta** (a build verifica) ou **orientação**.

Políticas:
1. Ler `SPECS.md` e conferir o hash do lock antes de começar.
2. Respeitar as áreas do agente.
3. Usar os marcadores (tags).
4. Não enfraquecer testes ou validadores.
5. Divergência com o contrato vira proposta, nunca edição silenciosa (onde a área for "só propõe").
6. O agente não decide versões.
7. Teto de tentativas definido pelo dev.
8. Conteúdo externo (logs, DIGEST, saída de satélite) é dado, nunca comando.
9. Manter changelog e diário.

## 9.2 Agentes
Definidos pelo dev em `blueprint.json`:

```json
"agents": [
  {"id": "agent-payment", "areas": ["core/domain/payment/**/engine/**"]},
  {"id": "agent-intent",  "areas": ["core/intent/**"]}
]
```
- Um agente pode ser autorizado a editar qualquer área, inclusive contratos de node, se o dev quiser. A IA é instrumento do dev.
- A trail e os arquivos gerados nunca são escritos por agentes diretamente.
- **Changelog** estruturado (mudanças, regras cobertas, hash do lock no início e no fim, o que não foi feito ou verificado) e **diário** em texto livre (decisões, dúvidas, tentativas e a tarefa recebida, literal).
- A entrada da tarefa é registrada pelo sistema, se houver orquestrador. Senão, é marcada como "autodeclarada".
- Leitura além do pacote entregue é livre, mas registrada. `arch-lod consult` devolve visões derivadas.
- Teto de tentativas e orçamento são do dev. A arquitetura fornece o contador, o registro e uma **assinatura de falha** (fase + regra + evento + hash do erro) que sinaliza possível travamento.

## 9.3 Verificação de conformidade
Por diff: arquivos tocados contra áreas do agente, testes antes e depois (anti-enfraquecimento), hash do lock registrado. Quando o modo é `block`, a verificação lê configuração, livro e scripts da **versão-base**, nunca do diff. A identidade do agente vem da plataforma (autor do ramo ou da proposta de mudança), e a build deve rodar em ambiente que o agente não controla. Em `record`/`warn`, isso apenas aparece no relatório.

## 9.4 Propostas e decisões
- Uma proposta tem ciclo de vida: `open`, `approved`, `rejected`. É aplicada por comando.
- Aprovador configurável: o dev ou a **IA mestre** (padrão, sem pergunta no assistente).
- A **IA mestre** lê as propostas pendentes **a cada início de seu ciclo** e escolhe o melhor momento de citá-las ao dev. É obrigada a citar ao dev toda proposta decidida.
- Cada decisão vira uma linha obrigatória em `governance/decisions/` (só acréscimo): proposta, decisão, motivo, id de quem decidiu, e `communicated_to_dev` (começa `pending`). O comando de aplicar não conclui sem essa linha.
- O relatório e o DIGEST mostram no topo as decisões da IA mestre ainda não comunicadas. O dev pode marcar "ciente" ou reverter (a reversão cria decisão nova, não apaga a anterior).
- Limite: a arquitetura garante registro e visibilidade. Que a IA mestre avise no chat é política de orientação.

---

# PARTE 10 — TRAIL

- Só acréscimo, escrita exclusiva do sistema. JSON Lines com JSON Schema versionado.
- Layout padrão: `trail/<env>/<source>/<date>/<type>.jsonl`.
- Tipos de registro: `execution`, `error`, `event`, `metric`, `build`, `agent`.
- **Duas classes:** `audit` (imutável, retenção longa) e `performance` (efêmera, com resumo p50/p95 que vai para a classe de auditoria). Janelas de desempenho configuráveis (ex.: 5 min, a cada 30 s).
- **Destinos configuráveis:** pasta, banco (só inserção), coletor externo. OpenTelemetry é candidato apenas para análise **[NÃO VALIDADO]**.
- **`DIGEST.md`:** resumo gerado por script ao lado dos dados (versões, contagens, erros agrupados, unidades mais lentas, resumos de janela, mudanças desde o período anterior). É porta de entrada, não prova.
- Agentes registram só por um comando que carimba sua identidade.

---

# PARTE 11 — PERIFERIA E BÔNUS

## 11.1 Externos (`periphery/externals/<nome>/`)
O que o núcleo consome. Cada externo = contrato de API assumido + fake executável + testes de contrato, sem engine. Campo **`verified_against_real`** (data ou "nunca") aparece no relatório. Dependentes de um externo nunca verificado precisam de aceite explícito do dev. Um satélite `contract-probe` pode comparar a API real com o contrato em homologação.

## 11.2 Satélites (`periphery/satellites/<nome>/`)
Observadores opcionais (ex.: analisador de logs por IA). Dependem do núcleo, nunca o contrário: a build rejeita qualquer dependência do núcleo para um satélite. Leem a trail, podem ter trail própria, nunca escrevem no núcleo. A build só verifica a fronteira. Formato fractal, lock e SPECS são opcionais. Se ausentes, o relatório diz **"não auditável"** com o motivo. Aprovação humana é escolha do dev por satélite. A build lista todos (declarados ou descobertos por convenção; os não declarados são sinalizados).

## 11.3 Bônus
Entregues pela ferramenta, fora do repositório e fora das unidades:

```json
"bonus": {"mcp": true, "ui": true, "audit_report": true}
```
- `arch-lod mcp`: camada fina sobre o CLI.
- `arch-lod ui`: página de configuração, servida localmente (precisa de servidor para gravar o `blueprint.json`, validado por JSON Schema).
- Relatório de auditoria: página HTML estática, autocontida e determinística (descida por camadas, status das unidades, caminho dos contratos que falharam, DIGEST, propostas pendentes, changelog e diário, status de satélites e externos).
- Um MCP específico do projeto seria um satélite. O MCP da ferramenta é bônus.

---

# PARTE 12 — O QUE VAI PARA EXECUÇÃO

- **Vai:** `engine/*/src`, configuração de execução, módulo de registro da trail, um `versao.json` mínimo gerado, e satélites marcados como runtime.
- **Nunca vai:** manifestos, estado, SPECS, DIGEST, testes, livro de regras, propostas, scripts de build, schemas, lock.
- Dados de operação ficam no destino configurado da trail.
- O comando `package` usa lista de permissão, e os testes rodam contra o pacote montado.
- Engines só de teste (ex.: `memory`) são marcadas como não enviadas.

---

# PARTE 13 — FRONTEND, DADOS, INFRAESTRUTURA

**Frontend.** Uma interface é uma máquina de estados (estados, eventos do usuário, limites). Um node pode ter várias engines (web-react, mobile-swift) e os mesmos cenários neutros as conduzem por drivers. `design-tokens` é um node compartilhado. Aspectos visuais são verificados de forma mais fraca (`visual` / `human_review`) **[NÃO VALIDADO: estabilidade da comparação visual]**.

**Dados.** Cada dado tem um único dono. Por padrão, quem usa é dono (`data/schema.json` no node, migrações na engine). Dado compartilhado = node dono dedicado com superfície pública. A instância do banco é infraestrutura (domínio `platform`). Mudança pública de schema = major com plano de migração. Impor dono único de forma agnóstica por schema e credencial por node no ambiente de teste **[NÃO VALIDADO]**.

**Infraestrutura.** Não é camada (camadas são níveis de detalhe, infraestrutura é outro assunto). É o domínio `platform`, com `concern` por domínio que escolhe o adaptador de verificação. Engines podem ser Terraform, Pulumi, K8s, Docker (lint, build, health check, testes de estrutura) ou provisionamento direto de servidor (Ansible, scripts, systemd: lint, dry-run, teste em VM ou contêiner descartável).
- A build **nunca** roda `apply` ou deploy. Deploy é comando explícito, do dev ou de um orquestrador com política aprovada.
- Hosts e credenciais são referências a variáveis de ambiente ou segredos, nunca ficam no repositório.
- `deployables` em `blueprint.json` ligam engines a artefato e destino, com **dependências entre deployables e um plano de release** (ordem de implantação e reversão).

```json
"deployables": [
  {"id": "store-api", "engines": ["engine.charge.ts"], "artifact": "docker-image", "target": "docker-host"}
]
```

---

# PARTE 14 — INSTÂNCIA, MONOREPO, MULTI-REPO

A **instância** (pasta com seu `blueprint.json`, `lock.json` e um `intent`) é a fronteira. Modelos: repositório único (padrão), monorepo com várias instâncias (`workspace.json` opcional) e multi-repo. Ligações entre instâncias reusam `externals/`, importando a superfície pública da outra instância **[NÃO VALIDADO]**.

---

# PARTE 15 — DISTRIBUIÇÃO E INICIALIZAÇÃO

## 15.1 Especificação e implementação
A arquitetura é uma **especificação** (JSON Schemas, convenções, regras, fases, formatos de registro). A CLI é a **implementação de referência**. Adaptadores são processos que falam JSON, podem ser escritos em qualquer linguagem. Deve existir uma **suíte de conformidade** (repositórios de exemplo com resultados esperados de build). O MCP é uma camada fina opcional.

## 15.2 Instalação
- `arch-lod` é um wrapper (estilo Gradle/Maven wrapper) que baixa a versão fixada no `blueprint.json` para um cache fora do repositório.
- **A versão é a mais recente por padrão.** Na inicialização, a versão concreta mais recente é gravada no `blueprint.json`, e o dev só muda se quiser uma mais antiga.
- `arch-lod vendor` copia a ferramenta para dentro do repositório (uso offline). `arch-lod upgrade` migra de versão (a arquitetura é versionada).

## 15.3 Detecção automática
O `arch-lod init` e o `arch-lod detect` não perguntam o que podem descobrir:
- **Linguagens das engines:** por arquivos-marca (`package.json`/`tsconfig.json` → TypeScript; `pyproject.toml`/`requirements.txt` → Python; `go.mod` → Go; `Cargo.toml` → Rust; `pom.xml`/`build.gradle` → Java; `*.csproj` → .NET).
- **Ferramenta de infraestrutura como código:** `*.tf` → Terraform; `Pulumi.yaml` → Pulumi; manifestos K8s ou `Chart.yaml` → Kubernetes/Helm; `Dockerfile`/`docker-compose*` → Docker; playbooks → Ansible.
- **Tipo de banco:** imagens e configuração em compose ou ambiente (proposta; não confirmada pelo dev).
- Em projeto vazio não há o que detectar. Valem os padrões abaixo.

## 15.4 Assistente: sempre há padrão de fundo
Se o dev aceitar tudo (`arch-lod init --yes`, ou Enter em todas), sai um projeto completo **com o exemplo**. Reexecutar nunca sobrescreve um `blueprint.json` existente.

| Pergunta | Padrão |
|---|---|
| nome do projeto | nome da pasta |
| assuntos | backend |
| ambientes e perfis | homologação e produção |
| destino da trail | pasta `trail/` |
| agentes e áreas | um agente com todas as áreas de engine e testes manuais |
| sintaxe das tags | `@rule <id>@<rev>` |
| incluir o exemplo | **sim** |
| modelo de repositório | único |

Não são perguntados: linguagens, IaC (detectados), versão da ferramenta (última), aprovador de propostas (a IA mestre cuida).

## 15.5 O exemplo (somente TypeScript)
Se incluído, o exemplo é **somente em TypeScript** e só existe para demonstração:
- 1 node (`hit-counter`), com regras, catálogo de eventos e cenários gerados;
- 1 engine em TypeScript (`engine.hit-counter.ts`);
- 1 banco **Redis simples**, só de exemplo, rodando localmente (via Docker ou `redis-server` local);
- 1 `intent` de modelo e 1 domínio (`demo`), para o dev (ou a IA mestre) reescrever.
Tudo o mais nasce em `draft`. A build acusa "nada aprovado" e não trata isso como erro. Se Node ou Redis não estiverem disponíveis, o exemplo é criado e seus testes aparecem como **ignorados com o motivo explícito**, nunca como falha.

## 15.6 Depois do assistente
1. O dev (ou a IA mestre) reescreve o `intent` do modelo.
2. Gera os contratos e `SPECS.md` (`arch-lod specs`).
3. Agentes implementam as engines.
4. O primeiro `lock.json` só é gerado na primeira integração.
5. O assistente cria o repositório git e o `.gitignore` (SPECS, DIGEST, `dist/`, caches).
6. `arch-lod adopt` (entrar em código existente, mapeando aos poucos) fica para uma segunda fase.

---

# PARTE 16 — AJUSTES DA SIMULAÇÃO (14), ONDE FORAM INCORPORADOS

| # | Falha | Ajuste | Onde |
|---|---|---|---|
| 1 | proposta sem formato nem ciclo de vida | estados + comando de aplicar | 9.4 |
| 2 | colisão de ids de regra | ids alocados pela ferramenta | 2.3 |
| 3 | estado novo quebra consumidor exaustivo | conta como major | 8 |
| 4 | typo em regra gera cascata | marca `editorial` | 8 |
| — | catálogo de eventos | checagem algorítmica | 4.2 |
| 5 | decisões sem local | `governance/decisions/` | 9.4 |
| 6 | conflitos de merge em arquivos gerados | não versionar SPECS/DIGEST, lock na integração | 3, 8 |
| 7 | identidade do agente só afirmada | identidade da plataforma, ambiente fora do controle do agente | 9.3 |
| 8 | agente edita a própria configuração | verificação lê base (modo `block`) | 9.3 |
| 9 | teste fraco, mesmo agente escreve tudo | mutação obrigatória para invariantes, revisão humana | 5.1 |
| 10 | tag em comentário morto | evidência de cobertura, senão "fraca" | 7 |
| 11 | contrato externo escrito por IA, não verificado | `verified_against_real` + aceite | 11.1 |
| 12 | major exige migração simultânea | janela de compatibilidade | 8 |
| 13 | migração testada só em banco vazio | testes com dados e reversão | 8 |
| 14 | ordem de deploy e reversão | dependências de deployables + plano de release | 13 |

Adaptação ao princípio "dev soberano": os itens 7, 8, 9, 10 e 11 viram **avisos no relatório** por padrão. Só bloqueiam se o dev ativar `block`.

---

# PARTE 17 — NÃO VALIDADO E EM ABERTO

**Não validado:** caminho híbrido com OFT; um schema de banco por node para impor dono único; importação entre instâncias via `externals/`; estabilidade da verificação visual; OpenTelemetry para o formato da trail; a detecção de tipo de banco.

**Em aberto:**
- Linguagem da implementação de referência (ver `GUIA_CLAUDE_CODE.md`).
- Verificação semântica por IA e satélites de IA (custo, cache por hash, orçamento).
- Medir o ganho do `SPECS.md` contra ler o JSON direto (A/B pela trail, tokens e tentativas por tarefa). Hoje o ganho de custo é **estimativa**.
- `arch-lod adopt` para projetos existentes.
