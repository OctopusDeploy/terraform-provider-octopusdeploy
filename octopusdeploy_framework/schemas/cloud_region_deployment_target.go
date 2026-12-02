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

const CloudRegionDeploymentTargetCommunicationStyle = "None"

type CloudRegionDeploymentTargetSchema struct{}

var _ EntitySchema = CloudRegionDeploymentTargetSchema{}

type CloudRegionDeploymentTargetModel struct {
	DefaultWorkerPoolID types.String `tfsdk:"default_worker_pool_id"`
	Endpoint            types.List   `tfsdk:"endpoint"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *CloudRegionDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *CloudRegionDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
}

type CloudRegionDeploymentTargetsDataSourceModel struct {
	CloudRegionDeploymentTargets types.List `tfsdk:"cloud_region_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s CloudRegionDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["default_worker_pool_id"] = optionalZeroString()

	return resourceSchema.Schema{
		Description: "This resource manages cloud region deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"endpoint": GetDeploymentTargetEndpointResourceBlock(),
		},
	}
}

func (s CloudRegionDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["cloud_region_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of cloud region deployment targets that match the filter(s).",
		GetCloudRegionDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing cloud region deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandCloudRegionDeploymentTarget(model CloudRegionDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewCloudRegionEndpoint()
	endpoint.DefaultWorkerPoolID = model.DefaultWorkerPoolID.ValueString()

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenCloudRegionDeploymentTarget writes an API cloud region target into the model, which holds the plan (refresh
// false) or the prior state (refresh true). See FlattenDeploymentTarget.
func FlattenCloudRegionDeploymentTarget(ctx context.Context, model *CloudRegionDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the cloud region deployment target endpoint", err.Error())
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.DefaultWorkerPoolID = ValueAfterApply(refresh, model.DefaultWorkerPoolID, types.StringValue(endpoint.DefaultWorkerPoolID))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	return diags
}

func GetCloudRegionDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"default_worker_pool_id": types.StringType,
		"endpoint":               GetDeploymentTargetEndpointListType(),
	})
}

func FlattenCloudRegionDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the cloud region deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetCloudRegionDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetCloudRegionDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"default_worker_pool_id": types.StringValue(endpoint.DefaultWorkerPoolID),
			"endpoint":               endpointList,
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}
