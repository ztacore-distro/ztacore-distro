permit(
    principal,
    action in [Action::"Deploy"],
    resource
) when {
    principal.trustDomain == resource.trustDomain &&
    principal.classification == resource.classification
};
