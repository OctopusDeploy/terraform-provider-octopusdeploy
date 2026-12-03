package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Process template steps are mapped through schemas.ProcessStepResourceModel, so they reuse the octopusdeploy_process_step
// mapping. The attributes templates do not support yet are left empty.

func platformHubProcessTemplateStepsFromModel(ctx context.Context, models []schemas.PlatformHubProcessTemplateStepModel) ([]*platformhubprocesstemplates.Step, diag.Diagnostics) {
	var diags diag.Diagnostics
	steps := make([]*platformhubprocesstemplates.Step, 0, len(models))
	for _, model := range models {
		processStep, modelDiags := platformHubProcessTemplateStepToProcessStepModel(model)
		diags.Append(modelDiags...)
		if diags.HasError() {
			return nil, diags
		}

		step := platformhubprocesstemplates.NewStep(model.Name.ValueString())
		diags.Append(mapProcessStepFromState(ctx, &processStep, &step.DeploymentStep)...)
		if diags.HasError() {
			return nil, diags
		}
		steps = append(steps, step)
	}
	return steps, diags
}

func platformHubProcessTemplateStepToProcessStepModel(model schemas.PlatformHubProcessTemplateStepModel) (schemas.ProcessStepResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	emptySet := types.SetValueMust(types.StringType, []attr.Value{})
	processStep := schemas.ProcessStepResourceModel{
		Name:                 model.Name,
		StartTrigger:         model.StartTrigger,
		PackageRequirement:   model.PackageRequirement,
		Condition:            model.Condition,
		Properties:           model.Properties,
		Type:                 model.Type,
		Slug:                 types.StringValue(""),
		IsDisabled:           model.IsDisabled,
		IsRequired:           model.IsRequired,
		Notes:                model.Notes,
		WorkerPoolID:         types.StringValue(""),
		WorkerPoolVariable:   model.WorkerPoolVariable,
		TenantTags:           emptySet,
		Environments:         emptySet,
		ExcludedEnvironments: emptySet,
		Channels:             emptySet,
		Container: &schemas.ProcessStepActionContainerModel{
			FeedID: types.StringNull(), Image: types.StringNull(), GitUrl: types.StringNull(), Dockerfile: types.StringNull(),
		},
		GitDependencies:     types.MapValueMust(schemas.ProcessStepGitDependencyObjectType(), map[string]attr.Value{}),
		ExecutionProperties: model.ExecutionProperties,
	}

	if model.PrimaryPackage != nil {
		processStep.PrimaryPackage = &schemas.ProcessStepPackageReferenceResourceModel{
			PackageID:           model.PrimaryPackage.PackageID,
			FeedID:              model.PrimaryPackage.FeedID,
			AcquisitionLocation: model.PrimaryPackage.AcquisitionLocation,
			Version:             model.PrimaryPackage.Version,
			Properties:          model.PrimaryPackage.Properties,
		}
	}

	packages := make(map[string]attr.Value, len(model.Packages.Elements()))
	for name, element := range model.Packages.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			diags.AddError("Unexpected package reference", fmt.Sprintf("package reference %q is a %T", name, element))
			return processStep, diags
		}
		attributes := map[string]attr.Value{"id": types.StringValue("")}
		for key, value := range object.Attributes() {
			attributes[key] = value
		}
		value, objectDiags := types.ObjectValue(schemas.ProcessStepPackageReferenceAttributeTypes(), attributes)
		diags.Append(objectDiags...)
		packages[name] = value
	}
	packageMap, mapDiags := types.MapValue(schemas.ProcessStepPackageReferenceObjectType(), packages)
	diags.Append(mapDiags...)
	processStep.Packages = packageMap
	return processStep, diags
}

func platformHubProcessTemplateStepsToModel(steps []*platformhubprocesstemplates.Step, prior []schemas.PlatformHubProcessTemplateStepModel) ([]schemas.PlatformHubProcessTemplateStepModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	priorByName := make(map[string]schemas.PlatformHubProcessTemplateStepModel, len(prior))
	for _, step := range prior {
		priorByName[step.Name.ValueString()] = step
	}

	models := make([]schemas.PlatformHubProcessTemplateStepModel, 0, len(steps))
	for _, step := range steps {
		if step == nil {
			continue
		}

		properties := make(map[string]attr.Value, len(step.Properties))
		for key, value := range step.Properties {
			properties[key] = types.StringValue(value.Value)
		}

		model := schemas.PlatformHubProcessTemplateStepModel{
			Name:               types.StringValue(step.Name),
			StartTrigger:       types.StringValue(string(step.StartTrigger)),
			PackageRequirement: types.StringValue(string(step.PackageRequirement)),
			Condition:          types.StringValue(string(step.Condition)),
			Properties:         types.MapValueMust(types.StringType, properties),
		}

		if len(step.Actions) > 1 {
			diags.AddWarning("Process template step has child steps",
				fmt.Sprintf("Step %q has %d actions. octopusdeploy_platform_hub_process_template does not support child steps yet, so it shows only the first action, and applying removes the others.", step.Name, len(step.Actions)))
		}

		var action *deployments.DeploymentAction
		if len(step.Actions) > 0 {
			action = step.Actions[0]
		}
		if action == nil {
			action = deployments.NewDeploymentAction(step.Name, "")
		}

		processStep := schemas.ProcessStepResourceModel{ExecutionProperties: types.MapNull(types.StringType)}
		if priorStep, ok := priorByName[step.Name]; ok {
			processStep.ExecutionProperties = priorStep.ExecutionProperties
		}
		diags.Append(mapProcessStepActionToState(action, &processStep)...)

		model.Type = processStep.Type
		model.IsDisabled = processStep.IsDisabled
		model.IsRequired = processStep.IsRequired
		model.Notes = processStep.Notes
		model.WorkerPoolVariable = processStep.WorkerPoolVariable
		model.ExecutionProperties = processStep.ExecutionProperties

		if processStep.PrimaryPackage != nil {
			model.PrimaryPackage = &schemas.PlatformHubProcessTemplatePackageModel{
				PackageID:           processStep.PrimaryPackage.PackageID,
				FeedID:              processStep.PrimaryPackage.FeedID,
				AcquisitionLocation: processStep.PrimaryPackage.AcquisitionLocation,
				Version:             processStep.PrimaryPackage.Version,
				Properties:          processStep.PrimaryPackage.Properties,
			}
		}

		// The server does not keep package reference IDs in Git, so they are dropped.
		packages := make(map[string]attr.Value, len(processStep.Packages.Elements()))
		for name, element := range processStep.Packages.Elements() {
			object, ok := element.(types.Object)
			if !ok {
				diags.AddError("Unexpected package reference", fmt.Sprintf("package reference %q is a %T", name, element))
				continue
			}
			attributes := make(map[string]attr.Value, len(object.Attributes()))
			for key, value := range object.Attributes() {
				if key != "id" {
					attributes[key] = value
				}
			}
			value, objectDiags := types.ObjectValue(schemas.PlatformHubProcessTemplatePackageAttributeTypes(), attributes)
			diags.Append(objectDiags...)
			packages[name] = value
		}
		packageMap, mapDiags := types.MapValue(schemas.PlatformHubProcessTemplatePackageObjectType(), packages)
		diags.Append(mapDiags...)
		model.Packages = packageMap

		models = append(models, model)
	}
	return models, diags
}

func platformHubProcessTemplateParametersFromModel(ctx context.Context, models []schemas.PlatformHubProcessTemplateParameterModel) ([]*platformhubprocesstemplates.Parameter, diag.Diagnostics) {
	var diags diag.Diagnostics
	parameters := make([]*platformhubprocesstemplates.Parameter, 0, len(models))
	for _, model := range models {
		displaySettings := map[string]string{}
		diags.Append(model.DisplaySettings.ElementsAs(ctx, &displaySettings, false)...)

		values := make([]*platformhubprocesstemplates.ParameterValue, 0, len(model.DefaultValues))
		for _, valueModel := range model.DefaultValues {
			scope := map[string][]string{}
			diags.Append(valueModel.Scope.ElementsAs(ctx, &scope, false)...)

			value := core.NewPropertyValue(valueModel.Value.ValueString(), false)
			if !valueModel.SensitiveValue.IsNull() {
				value = core.NewPropertyValue(valueModel.SensitiveValue.ValueString(), true)
			}
			values = append(values, &platformhubprocesstemplates.ParameterValue{Value: value, Scope: scope})
		}

		parameters = append(parameters, &platformhubprocesstemplates.Parameter{
			Name:            model.Name.ValueString(),
			Label:           model.Label.ValueString(),
			HelpText:        model.HelpText.ValueString(),
			IsOptional:      model.IsOptional.ValueBool(),
			DisplaySettings: displaySettings,
			Values:          values,
		})
	}
	return parameters, diags
}

func platformHubProcessTemplateParametersToModel(parameters []*platformhubprocesstemplates.Parameter, prior []schemas.PlatformHubProcessTemplateParameterModel) ([]schemas.PlatformHubProcessTemplateParameterModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	priorByName := make(map[string]schemas.PlatformHubProcessTemplateParameterModel, len(prior))
	for _, parameter := range prior {
		priorByName[parameter.Name.ValueString()] = parameter
	}

	models := make([]schemas.PlatformHubProcessTemplateParameterModel, 0, len(parameters))
	for _, parameter := range parameters {
		if parameter == nil {
			continue
		}

		displaySettings := make(map[string]attr.Value, len(parameter.DisplaySettings))
		for key, value := range parameter.DisplaySettings {
			displaySettings[key] = types.StringValue(value)
		}

		priorParameter := priorByName[parameter.Name]
		values := make([]schemas.PlatformHubProcessTemplateParameterValueModel, 0, len(parameter.Values))
		for i, value := range parameter.Values {
			if value == nil {
				continue
			}

			scope := make(map[string]attr.Value, len(value.Scope))
			for field, scopeValues := range value.Scope {
				elements := make([]attr.Value, 0, len(scopeValues))
				for _, scopeValue := range scopeValues {
					elements = append(elements, types.StringValue(scopeValue))
				}
				scopeSet, setDiags := types.SetValue(types.StringType, elements)
				diags.Append(setDiags...)
				scope[field] = scopeSet
			}
			scopeMap, mapDiags := types.MapValue(types.SetType{ElemType: types.StringType}, scope)
			diags.Append(mapDiags...)

			valueModel := schemas.PlatformHubProcessTemplateParameterValueModel{
				Value:          types.StringValue(value.Value.Value),
				SensitiveValue: types.StringNull(),
				Scope:          scopeMap,
			}
			// Octopus never returns a sensitive value, so keep the one Terraform last wrote.
			if value.Value.IsSensitive {
				valueModel.Value = types.StringValue("")
				if i < len(priorParameter.DefaultValues) {
					valueModel.SensitiveValue = priorParameter.DefaultValues[i].SensitiveValue
				}
			}
			values = append(values, valueModel)
		}

		models = append(models, schemas.PlatformHubProcessTemplateParameterModel{
			Name:            types.StringValue(parameter.Name),
			Label:           types.StringValue(parameter.Label),
			HelpText:        types.StringValue(parameter.HelpText),
			IsOptional:      types.BoolValue(parameter.IsOptional),
			DisplaySettings: types.MapValueMust(types.StringType, displaySettings),
			DefaultValues:   values,
		})
	}
	return models, diags
}
