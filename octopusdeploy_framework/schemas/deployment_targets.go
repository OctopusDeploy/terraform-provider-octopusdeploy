package schemas

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DeploymentTargetsSchema is the schema of the octopusdeploy_deployment_targets data source, which returns targets of
// every type.
type DeploymentTargetsSchema struct{}

type DeploymentTargetsDataSourceModel struct {
	CommunicationStyles types.List `tfsdk:"communication_styles"`
	DeploymentTargets   types.List `tfsdk:"deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s DeploymentTargetsSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["communication_styles"] = GetQueryCommunicationStylesDatasourceSchema()
	attributes["deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of deployment targets that match the filter(s).",
		GetDeploymentTargetsElementAttributeTypes(),
	)
	// The SDK data source had the implicit id attribute.
	attributes["id"] = datasourceSchema.StringAttribute{
		Computed:    true,
		Description: "The ID of this resource.",
	}

	return datasourceSchema.Schema{
		Description: "Provides information about existing deployment targets.",
		Attributes:  attributes,
	}
}

func GetDeploymentTargetsElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"endpoint": GetDeploymentTargetEndpointListType(),
	})
}

// FlattenDeploymentTargetsElement returns one item of octopusdeploy_deployment_targets: the shared attributes and the
// full endpoint, whatever the target's type.
func FlattenDeploymentTargetsElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	if diags.HasError() {
		return types.ObjectNull(GetDeploymentTargetsElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetDeploymentTargetsElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{"endpoint": endpointList},
	)
	diags.Append(objectDiags...)
	return object, diags
}
