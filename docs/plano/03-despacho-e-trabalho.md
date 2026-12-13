# 03-despacho-e-trabalho

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Sling/hook/convoy, fórmulas e moléculas (v1/v2), orders, ready work, work ladder/record e o dispatcher de controle. Pronto quando nenhum trabalho roteado ficar órfão ou estourar janela.

## Fila (P0/P1)
- gct-8ykop [P0] repair_workflow com fórmula irresolvível passa por todos os gates e só falha no dispatch
- gct-ro5zb [P1] mol-digest re-pour após wisp velho; bounds default do bd-list
- gct-ui4ba [P1] gc hook --claim estoura a janela de 2m40s
- gct-xiif [P1] Promoção de wisp compacto via SDK

## Backlog (P2/P3)
- gct-850j [P2]
- gct-r2lt [P2]

## Dependências externas e decisões
- Evidência: internal/{dispatch,sling,convoy,formula,molecule,orders,readywork,workladder,workrecord}; engdocs/architecture/{dispatch,formulas,orders}.md; docs/reference/specs/formula-spec-v2.md; .beads/formulas (102).

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
