# gct: plano único do gascity

> Índice do plano único do motor Gas City (`~/gascity`, rig gct, lane dc-use). Fila e backlog vivem nos componentes; cada item cita sua bead dona. Rodada de coordenação: bead `gct-zlo0q`. Precedente: `~/gc/docs/plano.md` (rodada gc).
> Premissa (2026-12-13): `~/gc` é a instância da cidade; o código-fonte do gc/gascity vive neste checkout `~/gascity`.

## Decisões vigentes do operador
- 2026-12-13: rodadas correlacionadas ao gc: gct (`~/gascity`), bd (`~/beads`), gcp (`~/gascity-packs`), uma por repo, no tracker de cada um.
- 2026-12-13: comunicação com outras sessões por `gc mail human`.
- 2026-12-13: Notion, Google Drive, Jira e Gmail indisponíveis nesta rodada; revisitar e alinhar depois.
- Aceite: protocolo FLEXT SOP done (`~/flext/docs/standards/engineering-sop.md`); nunca presumir que erro/warning se resolve sozinho.

## Regra de prioridade e tipo (das beads)
- P0 bloqueia o marco crítico atual; P1 fila do plano; P2 dependência externa ou decisão pendente; P3 backlog.
- `bug` = bugfix (worktree + bead); label `hotfix` = correção emergencial na tip; `feature` = funcionalidade nova; `task` = etapa.
- Um épico por arquivo de plano (label `plano`); bead filha com ponto fica sob o pai. Tipos nativos do tracker (epic, session, startup-health-episode, message, chore) são preservados; a regra de 4 tipos vale para trabalho novo.

## Componentes
| arquivo | escopo |
| --- | --- |
| 01-runtime-e-sessoes.md | providers de runtime, ciclo de sessão, fronteira worker, pools e saúde |
| 02-supervisor-controller-e-reconciliacao.md | supervisor, controller, reconciler v2, allocator, health patrol, hooks |
| 03-despacho-e-trabalho.md | sling/hook/convoy, fórmulas e moléculas, orders, ready work, work record |
| 04-beads-e-armazenamento-dolt.md | bead store, topologia/ciclo Dolt, storage classes, backup, federação |
| 05-control-plane-api-cli-e-eventos.md | CLI, API HTTP+SSE/OpenAPI/cliente, dashboard, eventos, mail/nudge, telemetria |
| 06-packs-e-configuracao.md | city.toml e packs, pin/cache, pack core, init, overlay, import |
| 07-doctor-manutencao-e-saude.md | doctor, manutenção/GC/backup Dolt, métricas, resiliência |
| 08-governanca-docs-e-gates.md | docs vivas (Mintlify+engdocs), gates Bazel/Make, release-gates, CI e governança de PR/fork |

## Dependências externas
- Notion, GDrive, Jira, Gmail: indisponíveis nesta rodada.
- `origin/HEAD` do rig deve apontar para a lane de integração antes de despejar `implement`.
- Mapa bead gct-id -> id do dono: aguardando retorno dos donos por mail.

## Histórico
| data | revisão | mudança |
| --- | --- | --- |
| 2026-12-13 | 1 | criação: premissa, decisões, regra de prioridade e 8 componentes mapeados do repo |
