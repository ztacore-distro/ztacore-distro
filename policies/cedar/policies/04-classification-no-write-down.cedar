# No write down the classification hierarchy
forbid(
    action in [Action::"Write", Action::"Deploy"],
    workload,
    resource
) when {
    workload.classification < resource.classification
}
