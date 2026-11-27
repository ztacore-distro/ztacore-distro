permit(
    principal,
    action in [Action::"Read", Action::"Write", Action::"Evidence"],
    resource
) when {
    principal.trustDomain == resource.trustDomain &&
    principal.classification <= resource.classification &&
    resource.classification == resource.classification
};
