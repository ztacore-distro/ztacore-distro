# Incident Response Runbook

## Purpose

This runbook defines initial incident response procedures for ZTA Core Distro deployments in DoD IL4/IL5 environments.

## Severity and Triage

- **SEV-1 (Critical):** suspected SPIRE CA/key compromise, cross-classification data exposure, control-plane compromise.
- **SEV-2 (High):** policy enforcement failure, unauthorized identity issuance, sustained audit logging failure.
- **SEV-3 (Medium):** degraded component availability, non-blocking compliance evidence gaps.

## Immediate Actions

1. **Contain**
   - Isolate affected namespaces/workloads with Cilium deny policies.
   - Disable compromised SPIRE registration entries or federation links.
   - Revoke/rotate affected credentials and secrets.
2. **Preserve Evidence**
   - Capture Gatekeeper audit logs, Hubble flows, SPIRE server/agent logs, Kubernetes audit events.
   - Export OSCAL/policy evidence artifacts from `dist/compliance/` and evidence collector outputs.
3. **Eradicate and Recover**
   - Rotate SPIRE CA/upstream authority material per `docs/operations/spire-ca-rotation.md`.
   - Reconcile Gatekeeper/Cilium policies from GitOps source of truth.
   - Rebuild compromised nodes/workloads from signed images/SBOM-verified artifacts.
4. **Post-Incident**
   - Record timeline, root cause, impacted controls, and corrective actions in POA&M.
   - Update SSP/control mappings and run `compliance/stig/scan.sh`.

## Escalation

- Notify platform security, ISSO/AO, and mission owner per local incident response policy.
- For suspected classified data spillage, follow DoD/component reporting requirements before system restoration.
