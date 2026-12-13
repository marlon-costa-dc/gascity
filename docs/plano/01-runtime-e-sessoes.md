# 01-runtime-e-sessoes

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Providers de runtime (tmux, subprocess, exec, k8s, acp, auto, hybrid, herdr), ciclo de vida de sessão, fronteira worker, pools e saúde. Pronto quando as beads P0/P1 do componente fecharem com prova de runtime.

## Fila (P0/P1)
- gct-uaa2h [P1] Saúde de sessão não vê o estado "ativo mas 401 em todo turno"
- gct-lv2pe [P1] Mail beads contadas como trabalho atribuído (respawn de pool); acceptor de hook-review do Codex; liveness 401

## Backlog (P2/P3)
- gct-1i8fm [P2] Teste do herdr falha com credencial contendo HOME

## Dependências externas e decisões
- Evidência: internal/runtime/ (73), internal/session/ (91), internal/worker/ (36); engdocs/architecture/session.md.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
