// No write down the classification hierarchy
forbid(
    principal,
    action in [Action::"Write", Action::"Deploy"],
    resource
) when {
    principal.classification < resource.classification
};
