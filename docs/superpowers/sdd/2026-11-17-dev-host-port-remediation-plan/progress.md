# SDD ledger — plan: docs/superpowers/plans/2026-11-17-dev-host-port-remediation-plan.md

Spec: docs/dev-port-allocation.md (2026-11-17)
Execution: subagent-driven

Pre-flight: no shared interfaces (tasks 1-4 target independent repos: anomaly, PIIS, modelink-press, spectre-suite; task 5 is cross-project verification after 1-4).

Task 1: complete (commits f85811d..60391c8, review: native self-review) — anomaly remapped to 20100-20105, host-facing defaults/docs/tests updated, container-internal refs unchanged.
Task 2: complete (commits <prev>..ac7d871, review: native self-review) — PIIS remapped to 20120-20123, host-facing config/CORS/defaults/tests updated.
Task 3: complete (commits <prev>..52cd2d3, review: native self-review) — modelink-press remapped to host 20140 (container 3001 preserved), dev defaults/proxy/docs updated.
Task 4: complete (commits <prev>..04a9467, review: native self-review) — spectre-suite monitoring remapped to 20160-20168 (compose, host-facing URLs/defaults, README, key host-access scripts/tools updated).
Task 5: in progress (final cross-project verification).
Task 5: complete (native self-review). Cross-check: no old collision host publishes remain in remediated compose/configs for anomaly/PIIS/modelink-press/spectre-suite. Follow-up fix committed in spectre-suite (ea414af) to align test expectation with remapped alertmanager host port.
Execution mode: switched to Native after subagent model-unavailable errors; tasks implemented and verified in-session.
