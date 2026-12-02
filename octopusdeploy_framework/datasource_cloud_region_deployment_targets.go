package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type cloudRegionDeploymentTargetsDataSource struct {
	*Config
}

func NewCloudRegionDeploymentTargetsDataSource() datasource.DataSource {
	return &cloudRegionDeploymentTargetsDataSource{}
}

func (*cloudRegionDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("cloud_region_deployment_targets")
}

func (*cloudRegionDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.CloudRegionDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *cloudRegionDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *cloudRegionDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.CloudRegionDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"cloud region deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.CloudRegionDeploymentTargetCommunicationStyle},
		schemas.GetCloudRegionDeploymentTargetElementAttributeTypes(),
		schemas.FlattenCloudRegionDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.CloudRegionDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("CloudRegionDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
