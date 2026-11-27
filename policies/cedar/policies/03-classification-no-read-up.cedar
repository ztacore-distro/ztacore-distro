// No read up the classification hierarchy
forbid(
    principal,
    action in [Action::"Read", Action::"Write", Action::"Evidence"],
    resource
) when {
    principal.classification > resource.classification
};
