# Validação de hipóteses

Situação dos itens **[NÃO VALIDADO]** tocados até agora.

## Saída specobject para o OpenFastTrace (M2) — não validada

`arch-lod trace --oft` gera o XML com os tipos `rule` e `impl`. O teste automatizado só confere que o XML é bem formado e tem os elementos esperados. **Nunca foi lido pelo OpenFastTrace.** Seguem pendentes os testes da seção 7: extensão incomum, id com ponto, cadeia de órfãos, cobertura via specobject, subida de revisão e hífen em nomes.

### Resultado de 2026-12-18 (substitui o "nunca foi lido" acima)

Rodado pelo dev: OpenFastTrace 4.12.1, imagem `eclipse-temurin:17-jre`, sobre três exportações de `arch-lod trace --oft` (arquivos `.oreqm`).

| Caso | Saída do OFT | Conforme o esperado |
|---|---|---|
| exemplo do `init` | `ok - 5 total` | sim |
| conformância `tags` | `not ok - 5 total, 1 direct`: só `r.unused` sem cobertura | sim |
| conformância `tags-broken` | `not ok - 6 total, 6 direct`: `orphaned`, `outdated`, `predated` | sim |

**Confirmado:** o XML é importado; ids com ponto e hífen funcionam; a cobertura por specobject funciona; diferença de revisão é detectada.

**Ainda pendente:** cadeia de órfãos com mais de um nível e extensão incomum.

**Limite:** o OFT conta a tag em comentário morto como cobertura. A força `weak` só aparece no `arch-lod trace`. O cabeçalho de engine errado também só é visto pelo `arch-lod`.
