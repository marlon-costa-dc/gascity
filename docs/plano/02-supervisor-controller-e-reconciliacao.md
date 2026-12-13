# 02-supervisor-controller-e-reconciliacao

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Supervisor machine-wide, loop do controller por cidade, session reconciler v2, allocator/pools, health patrol, hooks, fanout e reload de config. Pronto quando sessões de pool iniciarem e hooks persistentes forem coerentes.

## Fila (P0/P1)
- gct-bmg2z [P0] Hooks do Codex persistentes vs sessão gerenciada

## Backlog (P2/P3)
- gct-kwvs6 [P2] Sessões ad-hoc de pool ficam start-pending; reconciler não inicia e ignora wake

## Dependências externas e decisões
- Evidência: internal/{supervisor,reconcilekey,convergence,hooks,fanout}; cmd/gc/{cmd_supervisor.go,controller.go,session_reconciler.go,pool.go,allocator_*.go}; engdocs/architecture/{controller,reconciler-v2,health-patrol}.md.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
