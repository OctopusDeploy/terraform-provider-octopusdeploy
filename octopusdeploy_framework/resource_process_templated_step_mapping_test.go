package octopusdeploy_framework

import (
	"context"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actiontemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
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

// The templated child step mapping used to skip name and condition, so an import left them unset.
func TestMapProcessTemplatedChildStepActionToStateSetsNameAndCondition(t *testing.T) {
	ctx := context.Background()
	template := &actiontemplates.ActionTemplate{Properties: map[string]core.PropertyValue{}}
	action := deployments.NewDeploymentAction("Child", "Octopus.Script")
	action.SetID("00000000-0000-0000-0000-000000000002")
	action.Condition = "Variable"
	action.Properties = map[string]core.PropertyValue{
		"Octopus.Action.Template.Id":      core.NewPropertyValue("ActionTemplates-1", false),
		"Octopus.Action.Template.Version": core.NewPropertyValue("1", false),
	}
	parent := deployments.NewDeploymentStep("Parent")
	parent.SetID("00000000-0000-0000-0000-000000000001")
	parent.Actions = []*deployments.DeploymentAction{deployments.NewDeploymentAction("Parent", "Octopus.Script"), action}
	process := &deployments.DeploymentProcess{SpaceID: "Spaces-1", ProjectID: "Projects-1", Steps: []*deployments.DeploymentStep{parent}}
	process.SetID("deploymentprocess-Projects-1")

	state := schemas.ProcessTemplatedChildStepResourceModel{
		Parameters:          types.MapNull(types.StringType),
		ExecutionProperties: types.MapNull(types.StringType),
	}
	diags := mapProcessTemplatedChildStepActionToState(ctx, deploymentProcessWrapper{process}, parent, action, template, &state)
	require.False(t, diags.HasError(), "%v", diags)

	assert.Equal(t, types.StringValue("Child"), state.Name)
	assert.Equal(t, types.StringValue("Variable"), state.Condition)
}
