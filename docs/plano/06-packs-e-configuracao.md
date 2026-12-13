# 06-packs-e-configuracao

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Carregamento/composição de city.toml e packs, resolução/cache/pin, pack core embutido, init, overlay/materialização e import. Pronto quando config declarada = efetiva e as projeções tiverem dono único.

## Fila (P0/P1)
- gct-rza9p [P0] agentsctl dono único das skills projetadas
- gct-irfgy [P1] Materializer projeta symlinks absolutos em checkouts de rig
- gct-2t90v [P1] Pack gastown 0.1.13 confia GC_BEAD_ID (dono gascity-packs)

## Backlog (P2/P3)
- gct-s5nmt [P2] Projetor deve declarar ignore das próprias projeções
- gct-fsw51 [P2] Projeção faz git-add dos destinos

## Dependências externas e decisões
- Evidência: internal/config/ (72), internal/{packman,packregistry,builtinpacks,cityinit,overlay,materialize}; docs/reference/{config.md,system-packs.md}.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
