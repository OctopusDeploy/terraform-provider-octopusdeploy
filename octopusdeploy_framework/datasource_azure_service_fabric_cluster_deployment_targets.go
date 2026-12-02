package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type azureServiceFabricClusterDeploymentTargetsDataSource struct {
	*Config
}

func NewAzureServiceFabricClusterDeploymentTargetsDataSource() datasource.DataSource {
	return &azureServiceFabricClusterDeploymentTargetsDataSource{}
}

func (*azureServiceFabricClusterDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_service_fabric_cluster_deployment_targets")
}

func (*azureServiceFabricClusterDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.AzureServiceFabricClusterDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *azureServiceFabricClusterDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *azureServiceFabricClusterDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.AzureServiceFabricClusterDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"Azure service fabric cluster deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.AzureServiceFabricClusterDeploymentTargetCommunicationStyle},
		schemas.GetAzureServiceFabricClusterDeploymentTargetElementAttributeTypes(),
		schemas.FlattenAzureServiceFabricClusterDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.AzureServiceFabricClusterDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("AzureServiceFabricClusterDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
