package octopusdeploy_framework

import (
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubaccounts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/require"
)

func TestPlatformHubAccountAsReportsAnotherAccountType(t *testing.T) {
	account, err := platformhubaccounts.NewPlatformHubGenericOidcAccount("oidc")
	require.NoError(t, err)

	var diags diag.Diagnostics
	_, ok := platformHubAccountAs[*platformhubaccounts.PlatformHubAwsAccount](account, &diags)
	require.False(t, ok)
	require.True(t, diags.HasError())
}
