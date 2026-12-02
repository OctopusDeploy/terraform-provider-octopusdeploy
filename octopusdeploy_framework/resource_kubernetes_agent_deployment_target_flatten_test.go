package octopusdeploy_framework

import (
	"net/url"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kubernetesAgentDeploymentTargetFromServer(t *testing.T, uri string) *machines.DeploymentTarget {
	t.Helper()

	parsed, err := url.Parse(uri)
	require.NoError(t, err)

	target := machines.NewDeploymentTarget("target", machines.NewKubernetesTentacleEndpoint(parsed, "THUMBPRINT", true, "Polling", ""), []string{"Environments-1"}, []string{"role"})
	target.ID = "Machines-1"
	return target
}

// Octopus Server lowercases the host of a polling URI, while octopusdeploy_polling_subscription_id only generates
// uppercase subscription IDs. Like the SDK's diff suppression, keeping the configured casing avoids a permanent
// in-place update.
func TestKubernetesAgentDeploymentTargetKeepsUriCasing(t *testing.T) {
	testCases := []struct {
		name     string
		prior    string
		server   string
		expected string
	}{
		{"server lowercase vs generated uppercase", "poll://ABCDEF0123456789/", "poll://abcdef0123456789/", "poll://ABCDEF0123456789/"},
		{"mixed casing", "poll://AbCdEf0123456789/", "poll://abcdef0123456789/", "poll://AbCdEf0123456789/"},
		{"identical", "poll://abcdef0123456789/", "poll://abcdef0123456789/", "poll://abcdef0123456789/"},
		{"different subscription id", "poll://abcdef0123456789/", "poll://fedcba9876543210/", "poll://fedcba9876543210/"},
		{"trailing slash removed", "poll://abcdef0123456789", "poll://abcdef0123456789/", "poll://abcdef0123456789/"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			state := schemas.KubernetesAgentDeploymentTargetModel{URI: types.StringValue(testCase.prior)}

			diags := schemas.FlattenKubernetesAgentDeploymentTarget(&state, kubernetesAgentDeploymentTargetFromServer(t, testCase.server), true)

			require.False(t, diags.HasError())
			assert.Equal(t, testCase.expected, state.URI.ValueString())
		})
	}
}

// The SDK never read upgrade_locked back from the server, so state keeps the configured value.
func TestKubernetesAgentDeploymentTargetKeepsUpgradeLockedFromPriorState(t *testing.T) {
	state := schemas.KubernetesAgentDeploymentTargetModel{UpgradeLocked: types.BoolNull()}

	diags := schemas.FlattenKubernetesAgentDeploymentTarget(&state, kubernetesAgentDeploymentTargetFromServer(t, "poll://abcdef0123456789/"), true)

	require.False(t, diags.HasError())
	assert.True(t, state.UpgradeLocked.IsNull())
}
