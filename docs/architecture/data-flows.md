# ZTA core Distro Data Flow Diagrams

## 1. Workload Registration and Identity

```mermaid
sequenceDiagram
    participant W as Workload
    participant SDS as SPIRE SDS
    participant SA as SPIRE Agent
    participant SS as SPIRE Server
    participant CA as CA (Upstream)

    W->>SA: Connect to Workload API
    SA->>SS: k8s PSAT node attestation
    SS->>SA: Validate node identity
    SA->>SS: Workload attestation (k8s SA token)
    SS->>SA: Issue X.509-SVID + SPIFFE ID
    SA->>SDS: Deliver SVID to workload
    SDS->>W: Provide SVID + private key via socket
    W->>W: Use SVID for mTLS

```text

## 2. mTLS Handshake Between Workloads

```mermaid
sequenceDiagram
    participant C as Client Workload
    participant CS as Cilium (Client)
    participant SS as Cilium (Server)
    participant S as Server Workload

    C->>CS: Application data
    CS->>SS: WireGuard encrypted tunnel (node-to-node)
    SS->>S: Application data (decrypted)
    S->>SS: Response
    SS->>CS: WireGuard encrypted tunnel
    CS->>C: Response (decrypted)

    note over CS,SS: mTLS with X.509-SVID<br/>SPIFFE identity verification<br/>WireGuard encryption (FIPS-approved)

```text

## 3. Admission Control Flow (Gatekeeper + Rego)

```mermaid
flowchart TD
    A[User submits Pod spec] --> B[kube-apiserver]
    B --> C[Webhook: Gatekeeper]
    C --> D[OPA evaluates Rego policies]
    D --> E{Policy violation?}
    E -->|Yes| F[Deny admission<br/>Return violation message]
    E -->|No| G[Allow admission]
    G --> H[Pod scheduled to node]
    F --> I[User fixes manifest]
    I --> A

    style F fill:#ff9999,stroke:#333
    style G fill:#99ff99,stroke:#333

```text

## 4. Runtime Authorization Flow (Cedar ABAC)

```mermaid
sequenceDiagram
    participant W1 as Workload A (SECRET)
    participant CS as Cedar Sidecar
    participant W2 as Workload B (CUI Database)
    participant NP as Namespace (CUI)

    W1->>CS: Request READ on Workload B
    CS->>CS: Evaluate Cedar policy
    CS->>CS: Check: workload.classification <= resource.classification
    CS->>CS: Check: workload.trustDomain == resource.trustDomain
    alt Classification OK + Trust domain match
        CS-->>W1: ALLOW
    else Classification mismatch or trust domain mismatch
        CS-->>W1: DENY + audit log
    end
    CS->>CS: Log authorization decision (allow/deny)

```text

## 5. Policy Evidence Collection Flow (OSCAL)

```mermaid
flowchart LR
    GK[Gatekeeper Constraints] --> PEC[Policy Evidence Collector]
    CP[Cedar Policies] --> PEC
    CNP[Cilium NetworkPolicies] --> PEC
    SE[SPIRE Registration Entries] --> PEC

    PEC --> OSCAL[OSCAL Component Definition]
    OSCAL --> CTRL[NIST 800-53 Controls]
    CTRL --> SC7[SC-7 Boundary Protection]
    CTRL --> IA2[IA-2 Identification & Auth]
    CTRL --> AC3[AC-3 Access Enforcement]
    CTRL --> POAM[POA&M Updates]

    style OSCAL fill:#e1f5fe,stroke:#01579b
    style CTRL fill:#fff3e0,stroke:#e65100

```text

## 6. Cross-Cluster Trust Federation (SPIRE)

```mermaid
flowchart TD
    subgraph NIPR[nipr.example.mil - CUI]
        SS1[SPIRE Server NIPR]
        SA1[SPIRE Agent NIPR]
        W1[Workloads NIPR]
    end

    subgraph SIPR[sipr.example.mil - SECRET]
        SS2[SPIRE Server SIPR]
        SA2[SPIRE Agent SIPR]
        W2[Workloads SIPR]
    end

    TBS[Trust Bundle Sync Operator]

    SS1 -.->|Get bundle /bundle| TBS
    TBS -.->|Write bundle| SS2
    SS2 -.->|Get bundle /bundle| TBS
    TBS -.->|Write bundle| SS1

    SA1-->SS1
    W1-->SA1
    SA2-->SS2
    W2-->SA2

    W1-.->|mTLS| W2

    style TBS fill:#fff3e0,stroke:#e65100
    style SS1 fill:#e1f5fe,stroke:#01579b
    style SS2 fill:#e1f5fe,stroke:#01579b

    note over W1,W2: Cross-classification requires CDS approval

```text

## 7. CI/CD Pipeline Flow

```mermaid
flowchart TD
    A[Git Commit] --> B[GitHub Actions CI]
    B --> C[Lint: golangci-lint, hadolint, markdownlint]
    B --> D[Unit Tests: Go + OPA + Cedar]
    B --> E[Build: Binaries + Container Images]
    B --> F[Scan: Trivy + Checkov + kube-score]

    E --> G[Sign: cosign]
    G --> H[SBOM: syft]
    H --> I[Push to GHCR]
    I --> J[GitHub Release]

    J --> K[Helm Chart: OCI registry]
    K --> L[Iron Bank Submission]
    L --> M[Deploy to clusters via ArgoCD]

    style J fill:#e1f5fe,stroke:#01579b
    style L fill:#fff3e0,stroke:#e65100
    style M fill:#e8f5e9,stroke:#1b5e20

```text
