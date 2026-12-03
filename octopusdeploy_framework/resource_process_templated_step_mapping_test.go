package octopusdeploy_framework

import (
	"context"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actiontemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The server can return "true" for a configured "True" (seen with a worker pool and container set).
// The templated step mapping used to copy the server casing and fail with an inconsistent result.
func TestMapTemplatedActionPropertiesToStateKeepsBooleanCasing(t *testing.T) {
	ctx := context.Background()
	template := &actiontemplates.ActionTemplate{Properties: map[string]core.PropertyValue{}}
	action := deployments.NewDeploymentAction("Step", "Octopus.Script")
	action.Properties = map[string]core.PropertyValue{
		"Octopus.Action.RunOnServer": core.NewPropertyValue("true", false),
		"Custom.Text":                core.NewPropertyValue("value", false),
	}
	executionProperties := types.MapValueMust(types.StringType, map[string]attr.Value{
		"Octopus.Action.RunOnServer": types.StringValue("True"),
		"Custom.Text":                types.StringValue("VALUE"),
	})

	values, diags := mapTemplatedActionPropertiesToState(ctx, template, action, types.MapNull(types.StringType), executionProperties)
	require.False(t, diags.HasError(), "%v", diags)

	elements := values.ExecutionProperties.Elements()
	assert.Equal(t, types.StringValue("True"), elements["Octopus.Action.RunOnServer"])
	// Only boolean-like values keep the configured casing.
	assert.Equal(t, types.StringValue("value"), elements["Custom.Text"])
}
