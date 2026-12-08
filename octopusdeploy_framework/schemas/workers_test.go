package schemas

import (
	"net/url"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestFlattenWorkerTentacleUriAndThumbprint(t *testing.T) {
	pollingUri, _ := url.Parse("poll://abcdef/")
	kubernetesUri, _ := url.Parse("poll://k8s/")

	tests := []struct {
		name               string
		endpoint           machines.IEndpoint
		expectedUri        types.String
		expectedThumbprint types.String
	}{
		{"polling", machines.NewPollingTentacleEndpoint(pollingUri, "POLLTHUMB"), types.StringValue("poll://abcdef/"), types.StringValue("POLLTHUMB")},
		{"kubernetes", machines.NewKubernetesTentacleEndpoint(kubernetesUri, "K8STHUMB", false, "Polling", ""), types.StringValue("poll://k8s/"), types.StringValue("K8STHUMB")},
		{"kubernetes without configuration", &machines.KubernetesTentacleEndpoint{}, types.StringNull(), types.StringNull()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			worker := machines.NewWorker("worker", test.endpoint)
			flattened := FlattenWorker(worker).(types.Object).Attributes()

			if !flattened["uri"].Equal(test.expectedUri) {
				t.Errorf("expected uri %s, got %s", test.expectedUri, flattened["uri"])
			}
			if !flattened["thumbprint"].Equal(test.expectedThumbprint) {
				t.Errorf("expected thumbprint %s, got %s", test.expectedThumbprint, flattened["thumbprint"])
			}
		})
	}
}
