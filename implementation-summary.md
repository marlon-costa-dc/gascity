---
schema: gc.build.implementation-summary.v1
workflow:
  id: gct-eb11r
  formula: implement
methodology:
  pack: gascity
  name: implement
producer:
  formula: implement
  stage: summarize
  attempt: 3
status: approved
trace:
  upstream:
    - path: beads/gct-h9h77
      hash: bead:gct-h9h77
    - path: cmd/gc/api_state.go
      hash: sha256:033aa625aa16dd4cb540b51d5ad6119952f854982a9bb17b3d337abdae6f696a
    - path: cmd/gc/bd_env.go
      hash: sha256:1cf45cdd1ef553bf9cd2abd07d400e4c2a3b9f49d3a58048151a78e336dffe0d
    - path: cmd/gc/bd_inventory_trust.go
      hash: sha256:70cc429a357d7ea7a68e2d89a494da62ade016fd0de593f8b5def96a15da66b1
    - path: cmd/gc/beads_provider_lifecycle.go
      hash: sha256:1a6660a3704f54a5a39732e0456b5216e2fc87882ea7f5d6915be83a8659ffdd
    - path: cmd/gc/cmd_bd.go
      hash: sha256:4aa59b4919edf2ef1a4c1343515b3f4c24e39d7a2d1773147d69f074d9c2e965
    - path: cmd/gc/cmd_beads_city.go
      hash: sha256:6bec7f628e8e53eb5e073200cb064219ca06c42c33ea7911a1ff63008c661501
    - path: cmd/gc/cmd_beads_metadata_cas.go
      hash: sha256:1cfd5583d74f246c71a3331bd21fcd4c53de93c36ed209d36b7fed1b704824e3
    - path: cmd/gc/cmd_convoy.go
      hash: sha256:db3d34429d0e0cbf19e8d0ca955d39c1ad0839eaaf5e0752052ec951301c4f5d
    - path: cmd/gc/cmd_convoy_dispatch.go
      hash: sha256:3975986d8fa7be2f644d61be8fa9ef911ba71d7ea66783204b3124fdc008e093
    - path: cmd/gc/cmd_doctor_drift.go
      hash: sha256:dbff9bae14e70f0a86efd61e2f60d0eb922fcd6cf85ec74598f514edb24ed507
    - path: cmd/gc/cmd_dolt_cleanup.go
      hash: sha256:c89f1949c49df19ebff912bb2e22b13d0060be2576e58edd2afd22972853cd12
    - path: cmd/gc/cmd_event_emit.go
      hash: sha256:86f3786ce26dba0d294dfc17c7a6716d143a40c07376556c0545e297e22c2745
    - path: cmd/gc/cmd_formula.go
      hash: sha256:f4ee4f156f5292fb88e787754a634665bb5d4e77c9aaad4160eb3b74a9efa6de
    - path: cmd/gc/cmd_github.go
      hash: sha256:7267ee06a3e69d84928e35c09f0ef80d6e6f1608538ecac125b97df6d6b30762
    - path: cmd/gc/cmd_rig.go
      hash: sha256:4acb0e10ea7aaca58649c1b1116ac0d23282c954ac9ce189e567bcb53c86e618
    - path: cmd/gc/cmd_rig_endpoint.go
      hash: sha256:dbdf75df93cba6a737c358f683069f229d607349a570383214a277be587026ed
    - path: cmd/gc/cmd_sling.go
      hash: sha256:980feb0edf05b6321d68d1a89a86d4841a2f6f1099544a5b304e238ceccc4621
    - path: cmd/gc/dolt_cleanup_discovery.go
      hash: sha256:5ccbfaad49a20f8af474eea56ccdabc751b7874404550ecc57a0dc1c384fcd28
    - path: cmd/gc/dolt_cleanup_port.go
      hash: sha256:ffecba943789a82b3cd95ec9f641076c385685b37b8ebe3968e7cf349fb0b4d3
    - path: cmd/gc/dolt_config_state.go
      hash: sha256:57708548a7d975628e4092fd7e0400738554281aeee9334df317be27ac643f74
    - path: cmd/gc/graph_placement.go
      hash: sha256:876eafb082c4f163ca13931447ba74ecb90b647ef41187d25d466c02ff2de7ab
    - path: cmd/gc/hook_claim_input_purge.go
      hash: sha256:98c724a4ebd04f82ff672e8d5b4c51ea67cabbec9bf1964f5b204cd143192ee7
    - path: cmd/gc/main.go
      hash: sha256:792e559d822ef0db7a91be4b0c55941d4532f810b049d284f130788364992fd8
    - path: cmd/gc/rig_import.go
      hash: sha256:2ad109828605c90f67c09ea95e96d726733712567829568342051ec0030fe83a
    - path: cmd/gc/rig_import_census.go
      hash: sha256:18d65b1630c99ff4caf589ce3c80baea717c8f18f4854ee2660cb690cb3cf39b
    - path: cmd/gc/rig_scope_resolution.go
      hash: sha256:74f4ae7825e45eae13deb089e35fb844eebf79f9623c96f5316f2592c98b2123
    - path: cmd/gc/wisp_step_api.go
      hash: sha256:0a9ad06f8784c907df4e5f2bfc76127e706db7f3f8ab13a9099cd3d32ba26326
    - path: internal/config/config.go
      hash: sha256:65f4fda2888abdd0ec0c334bb5a3a4a9f98db3604bb48d21251f70ab899a087a
    - path: internal/config/patch.go
      hash: sha256:95cac8588816e86d4f85901694b333ecbe075590da234ce2252e4b6dd20a5af4
  coverage:
    - id: REQ-001
      status: covered
---

## Summary

Implemented `Rig.store_dir` support (bead gct-h9h77): added the `store_dir` field to `config.Rig` and `RigPatch`, with `EffectiveStoreDir`/`EffectiveStoreRoot` accessors that fall back to `<Path>/.beads`. Centralized store-scope resolution across `resolveRigPaths`, `rigOwningDir`, `rigConfigForScopeRoot`, `bdRuntimeEnvForRigReportingContext`, `convoyStoreCandidates`, and related endpoint/config helpers so rigs whose bead store lives outside their repository resolve correctly.

Drain policy: separate. Item result class: completed (gct-h9h77). Selected anchors: gct-h9h77, gct-eb11r. Report path: /home/marlonsc/gascity/worktrees/gct-h9h77/implementation-summary.md. Commit refs: not yet committed (changes staged on wip/gct-h9h77; base revision 26c64d94c).

## Intended Behavior

Rigs without `store_dir` keep working unchanged (store assumed at `<Path>/.beads`). Rigs with `store_dir` set resolve all beads store reads/writes and scope routing through that external location. Patch-based layered config can override `store_dir`.

## Changed Files

- cmd/gc/api_state.go
- cmd/gc/bd_env.go
- cmd/gc/bd_inventory_trust.go
- cmd/gc/beads_provider_lifecycle.go
- cmd/gc/cmd_bd.go
- cmd/gc/cmd_beads_city.go
- cmd/gc/cmd_beads_metadata_cas.go
- cmd/gc/cmd_convoy.go
- cmd/gc/cmd_convoy_dispatch.go
- cmd/gc/cmd_doctor_drift.go
- cmd/gc/cmd_dolt_cleanup.go
- cmd/gc/cmd_event_emit.go
- cmd/gc/cmd_formula.go
- cmd/gc/cmd_github.go
- cmd/gc/cmd_rig.go
- cmd/gc/cmd_rig_endpoint.go
- cmd/gc/cmd_sling.go
- cmd/gc/dolt_cleanup_discovery.go
- cmd/gc/dolt_cleanup_port.go
- cmd/gc/dolt_config_state.go
- cmd/gc/graph_placement.go
- cmd/gc/hook_claim_input_purge.go
- cmd/gc/main.go
- cmd/gc/rig_import.go
- cmd/gc/rig_import_census.go
- cmd/gc/rig_scope_resolution.go
- cmd/gc/wisp_step_api.go
- internal/config/config.go
- internal/config/patch.go

| ID | Status |
| --- | --- |
| REQ-001 | covered |

## Verification

Build: `go build ./...` (exit 0). Tests: `go test ./internal/config/` (exit 0, 28.076s). Validator: `GC_BEAD_ID=gct-y258h GC_RIG_ROOT=/home/marlonsc/gascity/worktrees/gct-h9h77 /home/marlonsc/.gc/cache/repos/9994c1fc03513f09c6d1d97ed0359c8f270c7523b869578bb7f10b87962c6551/gascity/assets/scripts/checks/build-artifact-valid.sh` (exit 0).

## Remaining Risks

Some lower-frequency call sites still derive store paths from `rig.Path`; these retain the legacy fallback and remain compatible. Full migration of every scope operation to `EffectiveStoreRoot` is incremental. Operator recovery: if validation fails, inspect gc.attempt_log on gct-dkt0k and repair this file in place.
