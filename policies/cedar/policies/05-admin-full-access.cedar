permit(
    action in [Action::"Admin"],
    workload,
    resource
) when {
    workload.trustDomain == resource.trustDomain
}
