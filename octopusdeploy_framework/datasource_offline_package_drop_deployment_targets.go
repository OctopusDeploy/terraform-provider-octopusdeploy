package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type offlinePackageDropDeploymentTargetsDataSource struct {
	*Config
}

func NewOfflinePackageDropDeploymentTargetsDataSource() datasource.DataSource {
	return &offlinePackageDropDeploymentTargetsDataSource{}
}

func (*offlinePackageDropDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("offline_package_drop_deployment_targets")
}

func (*offlinePackageDropDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.OfflinePackageDropDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *offlinePackageDropDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *offlinePackageDropDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.OfflinePackageDropDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"offline package drop deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.OfflinePackageDropDeploymentTargetCommunicationStyle},
		schemas.GetOfflinePackageDropDeploymentTargetElementAttributeTypes(),
		schemas.FlattenOfflinePackageDropDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.OfflinePackageDropDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("OfflinePackageDropDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
