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

const AzureCloudServiceDeploymentTargetCommunicationStyle = "AzureCloudService"

type AzureCloudServiceDeploymentTargetSchema struct{}

var _ EntitySchema = AzureCloudServiceDeploymentTargetSchema{}

type AzureCloudServiceDeploymentTargetModel struct {
	AccountID               types.String `tfsdk:"account_id"`
	CloudServiceName        types.String `tfsdk:"cloud_service_name"`
	DefaultWorkerPoolID     types.String `tfsdk:"default_worker_pool_id"`
	Endpoint                types.List   `tfsdk:"endpoint"`
	Slot                    types.String `tfsdk:"slot"`
	StorageAccountName      types.String `tfsdk:"storage_account_name"`
	SwapIfPossible          types.Bool   `tfsdk:"swap_if_possible"`
	UseCurrentInstanceCount types.Bool   `tfsdk:"use_current_instance_count"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *AzureCloudServiceDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *AzureCloudServiceDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
}

type AzureCloudServiceDeploymentTargetsDataSourceModel struct {
	AzureCloudServiceDeploymentTargets types.List `tfsdk:"azure_cloud_service_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s AzureCloudServiceDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["account_id"] = resourceSchema.StringAttribute{Required: true}
	attributes["cloud_service_name"] = resourceSchema.StringAttribute{Required: true}
	attributes["default_worker_pool_id"] = optionalZeroString()
	attributes["slot"] = optionalZeroString()
	attributes["storage_account_name"] = resourceSchema.StringAttribute{Required: true}
	attributes["swap_if_possible"] = optionalZeroBool()
	attributes["use_current_instance_count"] = optionalZeroBool()

	return resourceSchema.Schema{
		Description: "This resource manages Azure cloud service deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"endpoint": GetDeploymentTargetEndpointResourceBlock(),
		},
	}
}

func (s AzureCloudServiceDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["azure_cloud_service_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of Azure cloud service deployment targets that match the filter(s).",
		GetAzureCloudServiceDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing Azure cloud service deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandAzureCloudServiceDeploymentTarget(model AzureCloudServiceDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewAzureCloudServiceEndpoint()
	endpoint.AccountID = model.AccountID.ValueString()
	endpoint.CloudServiceName = model.CloudServiceName.ValueString()
	endpoint.DefaultWorkerPoolID = model.DefaultWorkerPoolID.ValueString()
	endpoint.Slot = model.Slot.ValueString()
	endpoint.StorageAccountName = model.StorageAccountName.ValueString()
	endpoint.SwapIfPossible = model.SwapIfPossible.ValueBool()
	endpoint.UseCurrentInstanceCount = model.UseCurrentInstanceCount.ValueBool()

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenAzureCloudServiceDeploymentTarget writes an API Azure cloud service target into the model, which holds the
// plan (refresh false) or the prior state (refresh true). See FlattenDeploymentTarget.
func FlattenAzureCloudServiceDeploymentTarget(ctx context.Context, model *AzureCloudServiceDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Azure cloud service deployment target endpoint", err.Error())
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.AccountID = ValueAfterApply(refresh, model.AccountID, types.StringValue(endpoint.AccountID))
	model.CloudServiceName = ValueAfterApply(refresh, model.CloudServiceName, types.StringValue(endpoint.CloudServiceName))
	model.DefaultWorkerPoolID = ValueAfterApply(refresh, model.DefaultWorkerPoolID, types.StringValue(endpoint.DefaultWorkerPoolID))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	model.Slot = ValueAfterApply(refresh, model.Slot, types.StringValue(endpoint.Slot))
	model.StorageAccountName = ValueAfterApply(refresh, model.StorageAccountName, types.StringValue(endpoint.StorageAccountName))
	model.SwapIfPossible = ValueAfterApply(refresh, model.SwapIfPossible, types.BoolValue(endpoint.SwapIfPossible))
	model.UseCurrentInstanceCount = ValueAfterApply(refresh, model.UseCurrentInstanceCount, types.BoolValue(endpoint.UseCurrentInstanceCount))
	return diags
}

func GetAzureCloudServiceDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"account_id":                 types.StringType,
		"cloud_service_name":         types.StringType,
		"default_worker_pool_id":     types.StringType,
		"endpoint":                   GetDeploymentTargetEndpointListType(),
		"slot":                       types.StringType,
		"storage_account_name":       types.StringType,
		"swap_if_possible":           types.BoolType,
		"use_current_instance_count": types.BoolType,
	})
}

func FlattenAzureCloudServiceDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Azure cloud service deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetAzureCloudServiceDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetAzureCloudServiceDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"account_id":                 types.StringValue(endpoint.AccountID),
			"cloud_service_name":         types.StringValue(endpoint.CloudServiceName),
			"default_worker_pool_id":     types.StringValue(endpoint.DefaultWorkerPoolID),
			"endpoint":                   endpointList,
			"slot":                       types.StringValue(endpoint.Slot),
			"storage_account_name":       types.StringValue(endpoint.StorageAccountName),
			"swap_if_possible":           types.BoolValue(endpoint.SwapIfPossible),
			"use_current_instance_count": types.BoolValue(endpoint.UseCurrentInstanceCount),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}
