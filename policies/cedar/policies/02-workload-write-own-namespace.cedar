permit(
    principal,
    action in [Action::"Write", Action::"Deploy"],
    resource
) when {
    principal.trustDomain == resource.trustDomain &&
    principal.classification == resource.classification
};
