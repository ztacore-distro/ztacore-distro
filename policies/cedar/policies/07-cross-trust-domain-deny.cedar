// Deny cross-trust-domain access
forbid(
    principal,
    action in [Action::"Read", Action::"Write", Action::"Admin", Action::"Deploy", Action::"Evidence"],
    resource
) when {
    principal.trustDomain != resource.trustDomain
};
