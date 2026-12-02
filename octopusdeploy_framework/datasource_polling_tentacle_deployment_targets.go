package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type pollingTentacleDeploymentTargetsDataSource struct {
	*Config
}

func NewPollingTentacleDeploymentTargetsDataSource() datasource.DataSource {
	return &pollingTentacleDeploymentTargetsDataSource{}
}

func (*pollingTentacleDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("polling_tentacle_deployment_targets")
}

func (*pollingTentacleDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.PollingTentacleDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *pollingTentacleDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *pollingTentacleDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.PollingTentacleDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"polling tentacle deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.PollingTentacleDeploymentTargetCommunicationStyle},
		schemas.GetPollingTentacleDeploymentTargetElementAttributeTypes(),
		schemas.FlattenPollingTentacleDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.PollingTentacleDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("PollingTentacleDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
