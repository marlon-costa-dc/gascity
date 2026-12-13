# 07-doctor-manutencao-e-saude

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Checks do doctor, manutenção/GC/compactação/backup do Dolt, métricas, análise de confiabilidade e endurecimento pós-incidente. Pronto quando o doctor terminar no budget sem abandonar checks e a manutenção executar DOLT_GC de verdade.

## Fila (P0/P1)
- gct-qpvnr [P0] Doctor sequencial, store reaberto por rig, WalkDir ilimitado

## Backlog (P2/P3)
- gct-jgp3b [P2] Lacunas de instrumentação do analyze reliability
- gct-vrt8x [P2] [maintenance.dolt] nunca roda DOLT_GC

## Dependências externas e decisões
- Evidência: internal/{doctor,reliability,resilience,doltorphan}; cmd/gc/{cmd_doctor*.go,cmd_maintenance.go,cmd_dolt_cleanup.go}; docs/troubleshooting/{dolt-bloat-recovery,bd-backup-cleanup}.md.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
