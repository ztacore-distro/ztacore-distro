package ztacore.noprivileged

deny(pod) := {
	msg |
	container := pod.spec.containers[_]
	container.securityContext.privileged == true
	msg := {
		"id": "ZDUP-001",
		"type": "K8sDS001",
		"details": {
			"comment": "Container is privileged and should not be privileged",
			"field": "spec.containers[].securityContext.privileged",
		},
	}
}
