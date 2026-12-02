package schemas

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const AzureWebAppDeploymentTargetCommunicationStyle = "AzureWebApp"

type AzureWebAppDeploymentTargetSchema struct{}

var _ EntitySchema = AzureWebAppDeploymentTargetSchema{}

type AzureWebAppDeploymentTargetModel struct {
	AccountID         types.String `tfsdk:"account_id"`
	Endpoint          types.List   `tfsdk:"endpoint"`
	ResourceGroupName types.String `tfsdk:"resource_group_name"`
	WebAppName        types.String `tfsdk:"web_app_name"`
	WebAppSlotName    types.String `tfsdk:"web_app_slot_name"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *AzureWebAppDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *AzureWebAppDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
}

type AzureWebAppDeploymentTargetsDataSourceModel struct {
	AzureWebAppDeploymentTargets types.List `tfsdk:"azure_web_app_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s AzureWebAppDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["account_id"] = resourceSchema.StringAttribute{Required: true}
	attributes["resource_group_name"] = resourceSchema.StringAttribute{Required: true}
	attributes["web_app_name"] = resourceSchema.StringAttribute{Required: true}
	attributes["web_app_slot_name"] = optionalZeroString()

	return resourceSchema.Schema{
		Description: "This resource manages Azure web app deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"endpoint": GetDeploymentTargetEndpointResourceBlock(),
		},
	}
}

func (s AzureWebAppDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["azure_web_app_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of Azure web app deployment targets that match the filter(s).",
		GetAzureWebAppDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing Azure web app deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandAzureWebAppDeploymentTarget(model AzureWebAppDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewAzureWebAppEndpoint()
	endpoint.AccountID = model.AccountID.ValueString()
	endpoint.ResourceGroupName = model.ResourceGroupName.ValueString()
	endpoint.WebAppName = model.WebAppName.ValueString()
	endpoint.WebAppSlotName = model.WebAppSlotName.ValueString()

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenAzureWebAppDeploymentTarget writes an API Azure web app target into the model, which holds the plan (refresh
// false) or the prior state (refresh true). See FlattenDeploymentTarget.
func FlattenAzureWebAppDeploymentTarget(ctx context.Context, model *AzureWebAppDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Azure web app deployment target endpoint", err.Error())
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.AccountID = ValueAfterApply(refresh, model.AccountID, types.StringValue(endpoint.AccountID))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	model.ResourceGroupName = ValueAfterApply(refresh, model.ResourceGroupName, types.StringValue(endpoint.ResourceGroupName))
	model.WebAppName = ValueAfterApply(refresh, model.WebAppName, types.StringValue(endpoint.WebAppName))
	model.WebAppSlotName = ValueAfterApply(refresh, model.WebAppSlotName, types.StringValue(endpoint.WebAppSlotName))
	return diags
}

func GetAzureWebAppDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"account_id":          types.StringType,
		"endpoint":            GetDeploymentTargetEndpointListType(),
		"resource_group_name": types.StringType,
		"web_app_name":        types.StringType,
		"web_app_slot_name":   types.StringType,
	})
}

func FlattenAzureWebAppDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Azure web app deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetAzureWebAppDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetAzureWebAppDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"account_id":          types.StringValue(endpoint.AccountID),
			"endpoint":            endpointList,
			"resource_group_name": types.StringValue(endpoint.ResourceGroupName),
			"web_app_name":        types.StringValue(endpoint.WebAppName),
			"web_app_slot_name":   types.StringValue(endpoint.WebAppSlotName),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}
