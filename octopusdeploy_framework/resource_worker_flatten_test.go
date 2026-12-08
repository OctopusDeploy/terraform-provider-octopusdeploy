package octopusdeploy_framework

import (
	"context"
	"net/url"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListeningTentacleWorkerFlatten(t *testing.T) {
	uri, err := url.Parse("https://myhost:10933/")
	require.NoError(t, err)
	worker := machines.NewWorker("worker", machines.NewListeningTentacleEndpoint(uri, "THUMBPRINT"))
	worker.ID = "Workers-1"
	worker.SpaceID = "Spaces-2"

	data := &schemas.ListeningTentacleWorkerResourceModel{
		Uri:     types.StringValue("https://MyHost:10933/"),
		SpaceID: types.StringNull(),
		ProxyID: types.StringValue("Proxies-1"),
	}
	diags := updateDataFromListeningTentacleWorker(context.Background(), data, worker)
	require.False(t, diags.HasError())

	assert.Equal(t, "https://MyHost:10933/", data.Uri.ValueString(), "keeps the configured casing")
	assert.Equal(t, "Spaces-2", data.SpaceID.ValueString(), "reads the space from the worker")
	assert.True(t, data.ProxyID.IsNull(), "a proxy removed on the server is no longer in state")
}

func TestSSHConnectionWorkerFlatten(t *testing.T) {
	endpoint := machines.NewSSHEndpoint("host", 22, "FINGERPRINT")
	endpoint.DotNetCorePlatform = "linux-arm64"
	worker := machines.NewWorker("worker", endpoint)
	worker.ID = "Workers-1"
	worker.SpaceID = "Spaces-2"

	data := &schemas.SSHConnectionWorkerResourceModel{SpaceID: types.StringValue("")}
	diags := updateDataFromSSHConnectionWorker(context.Background(), data, worker)
	require.False(t, diags.HasError())

	assert.Equal(t, "linux-arm64", data.DotnetPlatform.ValueString())
	assert.Equal(t, "Spaces-2", data.SpaceID.ValueString())
	assert.True(t, data.ProxyID.IsNull())
}

func TestWorkerFlattenRejectsOtherWorkerTypes(t *testing.T) {
	ssh := machines.NewWorker("worker", machines.NewSSHEndpoint("host", 22, "FINGERPRINT"))
	diags := updateDataFromListeningTentacleWorker(context.Background(), &schemas.ListeningTentacleWorkerResourceModel{}, ssh)
	assert.True(t, diags.HasError())

	uri, err := url.Parse("https://myhost:10933/")
	require.NoError(t, err)
	listening := machines.NewWorker("worker", machines.NewListeningTentacleEndpoint(uri, "THUMBPRINT"))
	diags = updateDataFromSSHConnectionWorker(context.Background(), &schemas.SSHConnectionWorkerResourceModel{}, listening)
	assert.True(t, diags.HasError())

	noEndpoint := &machines.Worker{}
	diags = updateDataFromSSHConnectionWorker(context.Background(), &schemas.SSHConnectionWorkerResourceModel{}, noEndpoint)
	assert.True(t, diags.HasError())
}

func TestFlattenTenantProjectEnvironmentIDs(t *testing.T) {
	assert.True(t, flattenTenantProjectEnvironmentIDs(types.ListNull(types.StringType), nil).IsNull())
	assert.True(t, flattenTenantProjectEnvironmentIDs(types.ListNull(types.StringType), []string{}).IsNull())

	configuredEmpty := types.ListValueMust(types.StringType, nil)
	result := flattenTenantProjectEnvironmentIDs(configuredEmpty, []string{})
	assert.False(t, result.IsNull())
	assert.Len(t, result.Elements(), 0)

	result = flattenTenantProjectEnvironmentIDs(types.ListNull(types.StringType), []string{"Environments-1"})
	assert.Len(t, result.Elements(), 1)
}

func TestWorkerFlattenKeepsAnEmptyProxyId(t *testing.T) {
	uri, err := url.Parse("https://myhost:10933/")
	require.NoError(t, err)
	worker := machines.NewWorker("worker", machines.NewListeningTentacleEndpoint(uri, "THUMBPRINT"))

	data := &schemas.ListeningTentacleWorkerResourceModel{Uri: types.StringValue("https://myhost:10933/"), ProxyID: types.StringValue("")}
	require.False(t, updateDataFromListeningTentacleWorker(context.Background(), data, worker).HasError())
	assert.Equal(t, types.StringValue(""), data.ProxyID, "a configured empty proxy_id must not become null")

	sshWorker := machines.NewWorker("worker", machines.NewSSHEndpoint("host", 22, "FINGERPRINT"))
	sshData := &schemas.SSHConnectionWorkerResourceModel{ProxyID: types.StringValue("")}
	require.False(t, updateDataFromSSHConnectionWorker(context.Background(), sshData, sshWorker).HasError())
	assert.Equal(t, types.StringValue(""), sshData.ProxyID, "a configured empty proxy_id must not become null")
}
