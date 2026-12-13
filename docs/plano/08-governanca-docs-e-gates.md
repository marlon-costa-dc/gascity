# 08-governanca-docs-e-gates

Épico dono: a criar no passo de épicos (label `plano`).

## Objetivo e critério de pronto
Documentação viva (Mintlify + engdocs), gates Bazel/Make, release gates, workflows de CI e governança de PR/fork. Pronto quando a ponta dc-use estiver verde e o gate de push não rodar a suíte inteira.

## Fila (P0/P1)
- gct-f451u [P0] Draft PR dispara workflows
- gct-y8hwq [P1]
- gct-p9ll8 [P1] Pre-push roda a suíte inteira
- gct-yxm6v [P1] Makefile engole test-host-path
- gct-84qbp [P1] Suíte de cmd/gc 663-900s
- gct-7vd8v [P1]

## Backlog (P2/P3)
- gct-pkapq [P2] Flaky de scripts
- gct-25lgz [P2] docs-render com mint@latest
- gct-v7dbi [P2] Bazel side-by-side
- gct-rq50a [P2] Pureza de testes
- gct-lxjuo [P2] Branches fork-only
- gct-ner9r [P2] Tip/CI dc-use vermelho

## Dependências externas e decisões
- Evidência: docs/ (docs.json, index.mdx), engdocs/ (architecture, design, specs, contributors, plans, runbooks), release-gates/, TESTING.md, MODULE.bazel, Makefile, .github/workflows/, FORK.md.
- origin/HEAD do rig deve apontar para dc-use antes de despachar implement.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
