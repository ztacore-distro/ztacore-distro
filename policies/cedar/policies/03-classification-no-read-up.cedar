# No read up the classification hierarchy
forbid(
    action in [Action::"Read", Action::"Write", Action::"Evidence"],
    workload,
    resource
) when {
    workload.classification > resource.classification
}
