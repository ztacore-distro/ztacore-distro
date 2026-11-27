permit(
    principal,
    action in [Action::"Admin"],
    resource
) when {
    principal.trustDomain == resource.trustDomain
};
