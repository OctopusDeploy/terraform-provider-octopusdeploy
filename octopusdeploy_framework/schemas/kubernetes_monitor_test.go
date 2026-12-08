package schemas

import (
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/kubernetesmonitors"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func kubernetesMonitorFromServer(installationID string) *kubernetesmonitors.KubernetesMonitor {
	id := uuid.MustParse(installationID)
	return &kubernetesmonitors.KubernetesMonitor{InstallationID: &id, MachineID: "Machines-1"}
}

func TestMapFromKubernetesMonitorToStateKeepsInstallationIDCasing(t *testing.T) {
	data := &KubernetesMonitorResourceModel{
		InstallationID:        types.StringValue("AABBCCDD-1111-2222-3333-444455556666"),
		AuthenticationToken:   types.StringUnknown(),
		CertificateThumbprint: types.StringUnknown(),
	}
	MapFromKubernetesMonitorToState(data, kubernetesMonitorFromServer("aabbccdd-1111-2222-3333-444455556666"), "token", "thumbprint")
	assert.Equal(t, "AABBCCDD-1111-2222-3333-444455556666", data.InstallationID.ValueString())

	data.InstallationID = types.StringValue("aabbccdd-1111-2222-3333-444455556666")
	MapFromKubernetesMonitorToState(data, kubernetesMonitorFromServer("11111111-1111-2222-3333-444455556666"), "token", "thumbprint")
	assert.Equal(t, "11111111-1111-2222-3333-444455556666", data.InstallationID.ValueString(), "a different ID comes from the server")

	data.InstallationID = types.StringNull()
	MapFromKubernetesMonitorToState(data, kubernetesMonitorFromServer("aabbccdd-1111-2222-3333-444455556666"), "", "")
	assert.Equal(t, "aabbccdd-1111-2222-3333-444455556666", data.InstallationID.ValueString(), "an import takes the server value")
}

func TestMapFromKubernetesMonitorToStateLeavesNoUnknownValues(t *testing.T) {
	data := &KubernetesMonitorResourceModel{
		InstallationID:        types.StringValue("aabbccdd-1111-2222-3333-444455556666"),
		AuthenticationToken:   types.StringUnknown(),
		CertificateThumbprint: types.StringUnknown(),
	}
	MapFromKubernetesMonitorToState(data, kubernetesMonitorFromServer("aabbccdd-1111-2222-3333-444455556666"), "", "")
	assert.True(t, data.AuthenticationToken.IsNull())
	assert.True(t, data.CertificateThumbprint.IsNull())
}
