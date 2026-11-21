# System Security Plan (SSP) Template
# ZTA Core Distro - DoD IL4/IL5
# Based on NIST SP 800-18 Rev 1 and NIST SP 800-53 Rev 5

# ============================================================================
# SECTION 1: SYSTEM IDENTIFICATION
# ============================================================================

**System Name:** ZTA Core Distro
**System Identifier:** ZTACORE-001
**System Owner:** ZTA Core Distro Maintainers
**System Operator:** Platform Engineering Team
**Authorization Boundary:** Kubernetes clusters running ZTA Core Distro components (SPIRE, Cilium, Gatekeeper, Cedar, operators)
**Classification:** {{CLASSIFICATION}}
**Trust Domain:** {{TRUST_DOMAIN}}
**Environment:** {{ENVIRONMENT}} (dev/staging/prod/sipr/nipr)
**Impact Level:** {{IMPACT_LEVEL}} (IL4 or IL5)
**Categorization:** Moderate / High (per FIPS 199)

# ============================================================================
# SECTION 2: SYSTEM DESCRIPTION
# ============================================================================

## 2.1 System Purpose
The ZTA Core Distro provides a production-hardened Zero Trust Architecture distribution for DoD Impact Levels 4/5, enabling compliance with DoD ZTA RA v2.0 (2027 deadline) and EO 14028 requirements.

## 2.2 System Components

| Component | Function | Classification | STIG Profile |
|-----------|----------|----------------|--------------|
| SPIFFE/SPIRE | Workload identity, mTLS, X.509-SVID issuance | {{CLASSIFICATION}} | N/A |
| Cilium | Microsegmentation, WireGuard encryption, Hubble observability | {{CLASSIFICATION}} | Container v1r8, K8s v1r12 |
| OPA Gatekeeper | Admission control, Rego policies, STIG enforcement | {{CLASSIFICATION}} | K8s v1r12 |
| Cedar | Runtime ABAC authorization, classification enforcement | {{CLASSIFICATION}} | N/A |
| Classification Labeler | Auto-labels resources by classification | {{CLASSIFICATION}} | K8s v1r12 |
| SPIRE Trust Bundle Sync | Cross-cluster SPIRE trust federation | {{CLASSIFICATION}} | N/A |
| Policy Evidence Collector | OSCAL component definition generation | {{CLASSIFICATION}} | N/A |
| External Secrets | Secret management via Vault | {{CLASSIFICATION}} | N/A |
| Cert-Manager | Certificate lifecycle management | {{CLASSIFICATION}} | N/A |

## 2.3 Data Flow
1. Workloads register with SPIRE → receive X.509-SVID
2. mTLS established via Cilium WireGuard encryption
3. Admission requests validated by Gatekeeper Rego policies
4. Runtime requests authorized by Cedar ABAC policies
5. Classification labels applied by Classification Labeler operator
6. Trust bundles synchronized across clusters by Trust Bundle Sync operator
7. Policy evidence collected and OSCAL component definitions generated

# ============================================================================
# SECTION 3: ROLES AND RESPONSIBILITIES
# ============================================================================

| Role | Name/Organization | Responsibilities |
|------|-------------------|------------------|
| Authorizing Official | {{AO_NAME}} | Accepts risk, grants ATO |
| ISSO | {{ISSO_NAME}} | Security oversight, POA&M management |
| System Owner | {{OWNER_NAME}} | System lifecycle management |
| Security Control Assessor | {{SCA_NAME}} | Independent control assessment |
| DevSecOps Team | {{TEAM_NAME}} | CI/CD, compliance automation |
| Platform Team | {{TEAM_NAME}} | Cluster operations, Cilium/SPIRE |

# ============================================================================
# SECTION 4: CONCEPT OF OPERATIONS
# ============================================================================

## 4.1 Operational Environment
- Kubernetes {{K8S_VERSION}} clusters
- {{ENVIRONMENT}} environment
- {{CLASSIFICATION}} classification boundary
- {{IMPACT_LEVEL}} impact level

## 4.2 Security Concepts
- Zero Trust: Never trust, always verify
- Least Privilege: Minimal access via ABAC
- Assume Breach: Microsegmentation limits blast radius
- Continuous Monitoring: Automated evidence collection

# ============================================================================
# SECTION 5: SECURITY CONTROL IMPLEMENTATION
# ============================================================================

## 5.1 Control Families Implemented

| Family | Controls | Implementation |
|--------|----------|----------------|
| AC - Access Control | AC-2, AC-3, AC-6 | Cedar ABAC, RBAC, NetworkPolicies |
| AT - Awareness & Training | AT-2, AT-3 | Contributor documentation, training |
| AU - Audit & Accountability | AU-2, AU-6, AU-12 | Gatekeeper audit, Hubble, evidence collector |
| CA - Assessment | CA-2, CA-5, CA-7 | STIG scans, continuous monitoring |
| CM - Configuration Management | CM-2, CM-6, CM-7 | GitOps, Helm, OSCAL |
| IA - Identification & Authentication | IA-2, IA-5 | SPIFFE/SPIRE, mTLS |
| IR - Incident Response | IR-4, IR-5 | Incident response plan, evidence |
| MA - Maintenance | MA-2, MA-4 | Controlled maintenance, remote maintenance |
| MP - Media Protection | MP-2, MP-6 | N/A (cloud-native) |
| PE - Physical & Environmental | PE-3, PE-5 | N/A (managed infrastructure) |
| PL - Planning | PL-2, PL-8 | SSP, security architecture |
| PS - Personnel Security | PS-3, PS-4 | Background checks, role-based access |
| RA - Risk Assessment | RA-3, RA-5 | Threat modeling, vulnerability scanning |
| SA - System & Services Acquisition | SA-3, SA-4, SA-9 | Developer security, external services |
| SC - System & Communications | SC-7, SC-8, SC-13, SC-28 | Cilium, WireGuard, encryption |
| SI - System & Information Integrity | SI-3, SI-4, SI-7 | Malicious code protection, monitoring |

# ============================================================================
# SECTION 6: PLAN OF ACTION AND MILESTONES (POA&M)
# ============================================================================

See `compliance/oscal/poam-template.json` for POA&M details.

# ============================================================================
# SECTION 7: INCIDENT RESPONSE
# ============================================================================

Incident response procedures are defined in `docs/operations/incident-response.md`.

# ============================================================================
# SECTION 8: CONTINGENCY PLANNING
# ============================================================================

Contingency procedures for SPIRE CA compromise, etcd failure, and cluster loss.

# ============================================================================
# APPENDIX A: CONTROL IMPLEMENTATION DETAILS
# ============================================================================

See `compliance/oscal/control-mappings/nist-800-53-rev5.yaml`

# ============================================================================
# APPENDIX B: EVIDENCE ARTIFACTS
# ============================================================================

- OSCAL component definition: `compliance/oscal/component-definition-template.json`
- STIG scan reports: `dist/compliance/`
- SBOMs: `dist/*.sbom.*.json`
- Cosign signatures: `dist/*.sig`
