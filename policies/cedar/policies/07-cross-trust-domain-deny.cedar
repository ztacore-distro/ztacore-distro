# Deny cross-trust-domain access
forbid(
    action in [Action::"Read", Action::"Write", Action::"Admin", Action::"Deploy", Action::"Evidence"],
    workload,
    resource
) when {
    workload.trustDomain != resource.trustDomain
}
