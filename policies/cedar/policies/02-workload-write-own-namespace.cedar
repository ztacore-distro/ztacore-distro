permit(
    action in [Action::"Write", Action::"Deploy"],
    workload,
    resource
) when {
    workload.trustDomain == resource.trustDomain
    workload.classification == resource.classification
}
