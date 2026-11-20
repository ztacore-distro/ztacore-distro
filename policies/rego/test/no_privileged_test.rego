package test

import data.lib.result

test_no_privileged_container {
	pod := {"apiVersion": "v1", "kind": "Pod", "metadata": {"name": "test-pod"}, "spec": {"containers": [{"name": "test", "securityContext": {"privileged": true}}]}}
	count(data.ztacore.noprivileged.deny(pod)) == 1
}
