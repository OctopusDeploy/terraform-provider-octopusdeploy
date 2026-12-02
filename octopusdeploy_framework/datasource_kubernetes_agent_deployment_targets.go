package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type kubernetesAgentDeploymentTargetsDataSource struct {
	*Config
}

func NewKubernetesAgentDeploymentTargetsDataSource() datasource.DataSource {
	return &kubernetesAgentDeploymentTargetsDataSource{}
}

func (*kubernetesAgentDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("kubernetes_agent_deployment_targets")
}

func (*kubernetesAgentDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.KubernetesAgentDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *kubernetesAgentDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *kubernetesAgentDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.KubernetesAgentDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"Kubernetes agent deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.KubernetesAgentDeploymentTargetCommunicationStyle},
		schemas.GetKubernetesAgentDeploymentTargetElementAttributeTypes(),
		schemas.FlattenKubernetesAgentDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.KubernetesAgentDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("KubernetesAgentDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
