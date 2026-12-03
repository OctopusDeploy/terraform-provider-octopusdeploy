package octopusdeploy_framework

import (
	"context"
	"net/url"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kubernetesAgentWorkerFromServer(t *testing.T, uri string) *machines.Worker {
	t.Helper()

	parsed, err := url.Parse(uri)
	require.NoError(t, err)

	worker := machines.NewWorker("worker", machines.NewKubernetesTentacleEndpoint(parsed, "THUMBPRINT", true, "Polling", ""))
	worker.ID = "Workers-1"
	worker.WorkerPoolIDs = []string{"WorkerPools-1"}
	return worker
}

// Octopus Server lowercases the host of a polling URI, while octopusdeploy_polling_subscription_id only generates
// uppercase subscription IDs. Keeping the configured casing avoids a permanent in-place update.
func TestKubernetesAgentWorkerKeepsUriCasing(t *testing.T) {
	testCases := []struct {
		name     string
		prior    string
		server   string
		expected string
	}{
		{"server lowercase vs generated uppercase", "poll://ABCDEF0123456789/", "poll://abcdef0123456789/", "poll://ABCDEF0123456789/"},
		{"identical", "poll://abcdef0123456789/", "poll://abcdef0123456789/", "poll://abcdef0123456789/"},
		{"different subscription id", "poll://abcdef0123456789/", "poll://fedcba9876543210/", "poll://fedcba9876543210/"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			prior := schemas.KubernetesAgentWorkerResourceModel{Uri: types.StringValue(testCase.prior)}

			state, diags := flattenKubernetesAgentWorkerResource(context.Background(), kubernetesAgentWorkerFromServer(t, testCase.server), &prior)

			require.False(t, diags.HasError())
			assert.Equal(t, testCase.expected, state.Uri.ValueString())
		})
	}
}

// The SDK never read upgrade_locked back from the server, so state keeps the configured value.
func TestKubernetesAgentWorkerKeepsUpgradeLockedFromPriorState(t *testing.T) {
	prior := schemas.KubernetesAgentWorkerResourceModel{UpgradeLocked: types.BoolNull()}

	state, diags := flattenKubernetesAgentWorkerResource(context.Background(), kubernetesAgentWorkerFromServer(t, "poll://abcdef0123456789/"), &prior)

	require.False(t, diags.HasError())
	assert.True(t, state.UpgradeLocked.IsNull())
}

// Octopus Server sorts worker pool IDs, so the planned order is kept when the server returns the same IDs.
func TestKubernetesAgentWorkerKeepsWorkerPoolOrder(t *testing.T) {
	worker := kubernetesAgentWorkerFromServer(t, "poll://abcdef0123456789/")
	worker.WorkerPoolIDs = []string{"WorkerPools-1", "WorkerPools-2"}

	prior := schemas.KubernetesAgentWorkerResourceModel{
		WorkerPoolIDs: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("WorkerPools-2"), types.StringValue("WorkerPools-1")}),
	}
	state, diags := flattenKubernetesAgentWorkerResource(context.Background(), worker, &prior)
	require.False(t, diags.HasError())
	assert.Equal(t, prior.WorkerPoolIDs, state.WorkerPoolIDs)

	prior.WorkerPoolIDs = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("WorkerPools-3")})
	state, diags = flattenKubernetesAgentWorkerResource(context.Background(), worker, &prior)
	require.False(t, diags.HasError())
	assert.Equal(t, []string{"WorkerPools-1", "WorkerPools-2"}, util.ExpandStringList(state.WorkerPoolIDs))
}
