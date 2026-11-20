permit(
    action in [Action::"Deploy"],
    workload,
    resource
) when {
    workload.trustDomain == resource.trustDomain
    workload.classification == resource.classification
}
