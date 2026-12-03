package octopusdeploy_framework

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stringMap(values map[string]string) types.Map {
	elements := make(map[string]attr.Value, len(values))
	for key, value := range values {
		elements[key] = types.StringValue(value)
	}
	return types.MapValueMust(types.StringType, elements)
}

func TestPlatformHubProcessTemplateStepsRoundTrip(t *testing.T) {
	ctx := context.Background()
	toolsPackage := types.ObjectValueMust(schemas.PlatformHubProcessTemplatePackageAttributeTypes(), map[string]attr.Value{
		"package_id":           types.StringValue("Tools"),
		"feed_id":              types.StringValue("#{Feed}"),
		"acquisition_location": types.StringValue("Server"),
		"version":              types.StringValue(""),
		"properties":           stringMap(map[string]string{"Extract": "True"}),
	})
	step := schemas.PlatformHubProcessTemplateStepModel{
		Name:               types.StringValue("Deploy"),
		Type:               types.StringValue("Octopus.TentaclePackage"),
		StartTrigger:       types.StringValue("StartWithPrevious"),
		PackageRequirement: types.StringValue("LetOctopusDecide"),
		Condition:          types.StringValue("Success"),
		Properties:         stringMap(map[string]string{"Octopus.Action.TargetRoles": "web"}),
		IsDisabled:         types.BoolValue(false),
		IsRequired:         types.BoolValue(true),
		Notes:              types.StringValue("Deploys the app"),
		WorkerPoolVariable: types.StringValue(""),
		PrimaryPackage: &schemas.PlatformHubProcessTemplatePackageModel{
			PackageID:           types.StringValue("MyApp"),
			FeedID:              types.StringValue("#{Feed}"),
			AcquisitionLocation: types.StringValue("ExecutionTarget"),
			Version:             types.StringValue(""),
			Properties:          stringMap(map[string]string{}),
		},
		Packages:            types.MapValueMust(schemas.PlatformHubProcessTemplatePackageObjectType(), map[string]attr.Value{"tools": toolsPackage}),
		ExecutionProperties: stringMap(map[string]string{"Octopus.Action.EnabledFeatures": "Octopus.Features.JsonConfigurationVariables"}),
	}

	steps, diags := platformHubProcessTemplateStepsFromModel(ctx, []schemas.PlatformHubProcessTemplateStepModel{step})
	require.False(t, diags.HasError(), "%v", diags)
	require.Len(t, steps, 1)
	require.Len(t, steps[0].Actions, 1)

	action := steps[0].Actions[0]
	assert.Equal(t, "Deploy", steps[0].Name)
	assert.Equal(t, "web", steps[0].Properties["Octopus.Action.TargetRoles"].Value)
	assert.Equal(t, "Octopus.TentaclePackage", action.ActionType)
	assert.True(t, action.IsRequired)
	assert.Equal(t, "MyApp", action.Properties["Octopus.Action.Package.PackageId"].Value)
	assert.Equal(t, "#{Feed}", action.Properties["Octopus.Action.Package.FeedId"].Value)
	assert.Equal(t, "True", action.Properties["Octopus.Action.Package.DownloadOnTentacle"].Value)
	require.Len(t, action.Packages, 2)
	for _, reference := range action.Packages {
		assert.Empty(t, reference.ID, "package references are sent without IDs")
	}

	// Simulate the server, which gives package references IDs.
	for _, reference := range action.Packages {
		reference.ID = "server-id"
	}
	models, diags := platformHubProcessTemplateStepsToModel(steps, []schemas.PlatformHubProcessTemplateStepModel{step})
	require.False(t, diags.HasError(), "%v", diags)
	require.Len(t, models, 1)
	assert.Equal(t, step, models[0])
}

func TestPlatformHubProcessTemplateStepsToModelWarnsAboutChildSteps(t *testing.T) {
	var steps []*platformhubprocesstemplates.Step
	require.NoError(t, json.Unmarshal([]byte(`[{"Name": "Parent", "Actions": [
		{"Name": "Parent", "ActionType": "Octopus.Script", "Properties": {}},
		{"Name": "Child", "ActionType": "Octopus.Script", "Properties": {}}
	]}]`), &steps))

	models, diags := platformHubProcessTemplateStepsToModel(steps, nil)
	assert.False(t, diags.HasError())
	assert.Equal(t, 1, diags.WarningsCount())
	require.Len(t, models, 1)
	assert.Equal(t, "Octopus.Script", models[0].Type.ValueString())
}

func TestPlatformHubProcessTemplateParametersRoundTrip(t *testing.T) {
	ctx := context.Background()
	emptyScope := types.MapValueMust(types.SetType{ElemType: types.StringType}, map[string]attr.Value{})
	environmentScope := types.MapValueMust(types.SetType{ElemType: types.StringType}, map[string]attr.Value{
		"Environment": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("Spaces-1/Environments-1")}),
	})
	parameters := []schemas.PlatformHubProcessTemplateParameterModel{
		{
			Name: types.StringValue("Secret"), Label: types.StringValue("Secret"), HelpText: types.StringValue(""), IsOptional: types.BoolValue(true),
			DisplaySettings: stringMap(map[string]string{"Octopus.ControlType": "Sensitive"}),
			DefaultValues: []schemas.PlatformHubProcessTemplateParameterValueModel{
				{Value: types.StringValue(""), SensitiveValue: types.StringValue("s3cret"), Scope: emptyScope},
			},
		},
		{
			Name: types.StringValue("Account"), Label: types.StringValue(""), HelpText: types.StringValue("Pick one"), IsOptional: types.BoolValue(false),
			DisplaySettings: stringMap(map[string]string{"Octopus.ControlType": "UsernamePasswordAccount"}),
			DefaultValues: []schemas.PlatformHubProcessTemplateParameterValueModel{
				{Value: types.StringValue("PlatformHubAccounts-1"), SensitiveValue: types.StringNull(), Scope: emptyScope},
				{Value: types.StringValue("PlatformHubAccounts-2"), SensitiveValue: types.StringNull(), Scope: environmentScope},
			},
		},
	}

	sent, diags := platformHubProcessTemplateParametersFromModel(ctx, parameters)
	require.False(t, diags.HasError(), "%v", diags)
	raw, err := json.Marshal(sent)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"Value":{"HasValue":true,"Hint":null,"NewValue":"s3cret"}`)
	assert.Contains(t, string(raw), `"Scope":{"Environment":["Spaces-1/Environments-1"]}`)

	// The server returns sensitive values without the value.
	var returned []*platformhubprocesstemplates.Parameter
	require.NoError(t, json.Unmarshal([]byte(`[
		{"Name": "Secret", "Label": "Secret", "HelpText": "", "IsOptional": true, "DisplaySettings": {"Octopus.ControlType": "Sensitive"},
		 "Values": [{"Value": {"HasValue": true, "NewValue": null}, "Scope": {}}]},
		{"Name": "Account", "Label": "", "HelpText": "Pick one", "IsOptional": false, "DisplaySettings": {"Octopus.ControlType": "UsernamePasswordAccount"},
		 "Values": [{"Value": "PlatformHubAccounts-1", "Scope": {}}, {"Value": "PlatformHubAccounts-2", "Scope": {"Environment": ["Spaces-1/Environments-1"]}}]}
	]`), &returned))

	models, diags := platformHubProcessTemplateParametersToModel(returned, parameters)
	require.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, parameters, models)

	// Without a prior value, as after an import, the sensitive value is unknown to Terraform.
	imported, diags := platformHubProcessTemplateParametersToModel(returned, nil)
	require.False(t, diags.HasError(), "%v", diags)
	assert.True(t, imported[0].DefaultValues[0].SensitiveValue.IsNull())
}
