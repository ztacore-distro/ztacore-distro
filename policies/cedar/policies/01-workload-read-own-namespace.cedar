permit(
    action in [Action::"Read", Action::"Write", Action::"Evidence"],
    workload,
    resource
) when {
    workload.trustDomain == resource.trustDomain
    workload.classification <= resource.classification
    resource.classification == resource.classification
}
