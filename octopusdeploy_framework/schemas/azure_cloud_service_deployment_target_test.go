package schemas

import (
	"context"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// Octopus Server no longer accepts Azure cloud service targets, so their acceptance tests are skipped. This checks
// the mapping offline instead.
func TestAzureCloudServiceDeploymentTargetExpandAndFlatten(t *testing.T) {
	model := AzureCloudServiceDeploymentTargetModel{
		AccountID:               types.StringValue("Accounts-1"),
		CloudServiceName:        types.StringValue("cloud-service"),
		DefaultWorkerPoolID:     types.StringNull(),
		Slot:                    types.StringValue("Staging"),
		StorageAccountName:      types.StringValue("storage-account"),
		SwapIfPossible:          types.BoolValue(true),
		UseCurrentInstanceCount: types.BoolNull(),
	}
	model.Name = types.StringValue("cloud service")

	target := ExpandAzureCloudServiceDeploymentTarget(model)
	endpoint, ok := target.Endpoint.(*machines.AzureCloudServiceEndpoint)
	require.True(t, ok)
	require.Equal(t, "Accounts-1", endpoint.AccountID)
	require.Equal(t, "cloud-service", endpoint.CloudServiceName)
	require.Equal(t, "", endpoint.DefaultWorkerPoolID)
	require.Equal(t, "Staging", endpoint.Slot)
	require.Equal(t, "storage-account", endpoint.StorageAccountName)
	require.True(t, endpoint.SwapIfPossible)
	require.False(t, endpoint.UseCurrentInstanceCount)

	target.ID = "Machines-1"
	refreshed := model
	require.False(t, FlattenAzureCloudServiceDeploymentTarget(context.Background(), &refreshed, target, true).HasError())
	require.Equal(t, "Machines-1", refreshed.ID.ValueString())
	require.Equal(t, model.AccountID, refreshed.AccountID)
	require.Equal(t, model.CloudServiceName, refreshed.CloudServiceName)
	require.True(t, refreshed.DefaultWorkerPoolID.IsNull(), "an unset value stays null")
	require.Equal(t, model.Slot, refreshed.Slot)
	require.Equal(t, model.StorageAccountName, refreshed.StorageAccountName)
	require.Equal(t, model.SwapIfPossible, refreshed.SwapIfPossible)
	require.True(t, refreshed.UseCurrentInstanceCount.IsNull(), "an unset value stays null")
	require.Empty(t, refreshed.Endpoint.Elements())
}
