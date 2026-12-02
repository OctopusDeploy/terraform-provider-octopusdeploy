package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type deploymentTargetsDataSource struct {
	*Config
}

func NewDeploymentTargetsDataSource() datasource.DataSource {
	return &deploymentTargetsDataSource{}
}

func (*deploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("deployment_targets")
}

func (*deploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.DeploymentTargetsSchema{}.GetDatasourceSchema()
}

func (d *deploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *deploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.DeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"deployment targets",
		data.DeploymentTargetsQueryModel,
		util.ExpandStringList(data.CommunicationStyles),
		schemas.GetDeploymentTargetsElementAttributeTypes(),
		schemas.FlattenDeploymentTargetsElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.DeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("DeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
