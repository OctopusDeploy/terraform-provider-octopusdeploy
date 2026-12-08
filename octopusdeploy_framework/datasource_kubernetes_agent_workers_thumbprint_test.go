package octopusdeploy_framework

import (
	"net/url"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
)

func TestKubernetesAgentWorkerHasThumbprint(t *testing.T) {
	uri, _ := url.Parse("poll://agent/")
	kubernetesWorker := machines.NewWorker("k8s", machines.NewKubernetesTentacleEndpoint(uri, "ABCDEF", false, "Polling", ""))
	pollingWorker := machines.NewWorker("polling", machines.NewPollingTentacleEndpoint(uri, "ABCDEF"))

	if !kubernetesAgentWorkerHasThumbprint(kubernetesWorker, "ABCDEF") {
		t.Error("expected matching thumbprint to match")
	}
	if !kubernetesAgentWorkerHasThumbprint(kubernetesWorker, "abcdef") {
		t.Error("expected thumbprint match to ignore case")
	}
	if kubernetesAgentWorkerHasThumbprint(kubernetesWorker, "123456") {
		t.Error("expected different thumbprint not to match")
	}
	if kubernetesAgentWorkerHasThumbprint(pollingWorker, "ABCDEF") {
		t.Error("expected non-kubernetes worker not to match")
	}
	if kubernetesAgentWorkerHasThumbprint(machines.NewWorker("empty", &machines.KubernetesTentacleEndpoint{}), "ABCDEF") {
		t.Error("expected worker without endpoint configuration not to match")
	}
}
