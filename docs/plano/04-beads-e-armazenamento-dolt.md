# 04-beads-e-armazenamento-dolt

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Bead store, topologia e ciclo do Dolt, storage classes, store binding/health, backup, federação e roteamento by-id. Pronto quando um servidor Dolt serve todos os stores com backup provado e sem skew de identidade.

## Fila (P0/P1)
- gct-dwrpx [P0] Siblings ForIntent by-id vs baseline nogo
- gct-mdu5n [P0] Identidade L1 canônica no preflight
- gct-ytdz9 [P1] .beads/config.yaml de rig reescrito para managed_city
- gct-z9rf5 [P1] Backup Dolt stale de flext_infra
- gct-k1mvt [P1] Flatten diverge o remoto de backup
- gct-crt [P1] bd config unset issue-prefix não remove a chave

## Backlog (P2/P3)
- gct-et2nw [P2] Timeouts do dolt-server sob carga
- gct-9uybj [P2] Porta BDPROXY1 autenticada
- gct-kdoru [P2] Scope watchdog do Dolt + fail-loud de order-dispatch
- gct-99jhy [P2] Teste bd init flaky
- gct-vww9g [P2] gc dolt health diz "Backups: none" com .darc frescos
- gct-7lbfx [P2] Backup relativo ao CWD

## Dependências externas e decisões
- Evidência: internal/beads/ (147), internal/{storebinding,storeref,storehealth,doltpool}; engdocs/architecture/beads.md; docs/reference/internal/beads-topology.md.
- Endpoint só por .gc/runtime/packs/dolt/dolt-state.json; nunca segundo servidor.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
