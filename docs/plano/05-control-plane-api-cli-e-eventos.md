# 05-control-plane-api-cli-e-eventos

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
CLI, API HTTP+SSE com contrato OpenAPI e cliente gerado, dashboard BFF/SPA, barramento de eventos, mail/nudge/extmsg, webhooks, export e telemetria. Pronto quando CLI e API forem projeções fiéis do mesmo contrato.

## Fila (P0/P1)
- (nenhuma bead aberta dedicada no recorte de 13/12)

## Backlog (P2/P3)
- (vazio)

## Dependências externas e decisões
- Relacionadas de outros componentes: gct-lv2pe (mail, principal em 01), gct-dwrpx (superfície CLI by-id, principal em 04).
- Evidência: internal/api/ (192), pkg/eventexport, internal/{events,mail,extmsg,nudgequeue,webhook*}; cmd/gc (801); docs/reference/{cli,api,events}.md.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
