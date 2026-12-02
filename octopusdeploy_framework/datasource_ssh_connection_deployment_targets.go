package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type sshConnectionDeploymentTargetsDataSource struct {
	*Config
}

func NewSSHConnectionDeploymentTargetsDataSource() datasource.DataSource {
	return &sshConnectionDeploymentTargetsDataSource{}
}

func (*sshConnectionDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("ssh_connection_deployment_targets")
}

func (*sshConnectionDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.SSHConnectionDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *sshConnectionDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *sshConnectionDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.SSHConnectionDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"SSH connection deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.SSHConnectionDeploymentTargetCommunicationStyle},
		schemas.GetSSHConnectionDeploymentTargetElementAttributeTypes(),
		schemas.FlattenSSHConnectionDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.SSHConnectionDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("SSHConnectionDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
