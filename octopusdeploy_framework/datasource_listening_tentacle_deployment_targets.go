package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type listeningTentacleDeploymentTargetsDataSource struct {
	*Config
}

func NewListeningTentacleDeploymentTargetsDataSource() datasource.DataSource {
	return &listeningTentacleDeploymentTargetsDataSource{}
}

func (*listeningTentacleDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("listening_tentacle_deployment_targets")
}

func (*listeningTentacleDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.ListeningTentacleDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *listeningTentacleDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *listeningTentacleDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.ListeningTentacleDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"listening tentacle deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.ListeningTentacleDeploymentTargetCommunicationStyle},
		schemas.GetListeningTentacleDeploymentTargetElementAttributeTypes(),
		schemas.FlattenListeningTentacleDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ListeningTentacleDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("ListeningTentacleDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
