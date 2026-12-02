package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type azureCloudServiceDeploymentTargetsDataSource struct {
	*Config
}

func NewAzureCloudServiceDeploymentTargetsDataSource() datasource.DataSource {
	return &azureCloudServiceDeploymentTargetsDataSource{}
}

func (*azureCloudServiceDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_cloud_service_deployment_targets")
}

func (*azureCloudServiceDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.AzureCloudServiceDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *azureCloudServiceDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *azureCloudServiceDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.AzureCloudServiceDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Like the SDK, this data source does not filter by deployment_id.
	query := data.DeploymentTargetsQueryModel
	query.DeploymentID = types.StringNull()

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"Azure cloud service deployment targets",
		query,
		[]string{schemas.AzureCloudServiceDeploymentTargetCommunicationStyle},
		schemas.GetAzureCloudServiceDeploymentTargetElementAttributeTypes(),
		schemas.FlattenAzureCloudServiceDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.AzureCloudServiceDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("AzureCloudServiceDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
