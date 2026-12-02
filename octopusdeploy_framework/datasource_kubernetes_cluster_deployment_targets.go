package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type kubernetesClusterDeploymentTargetsDataSource struct {
	*Config
}

func NewKubernetesClusterDeploymentTargetsDataSource() datasource.DataSource {
	return &kubernetesClusterDeploymentTargetsDataSource{}
}

func (*kubernetesClusterDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("kubernetes_cluster_deployment_targets")
}

func (*kubernetesClusterDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.KubernetesClusterDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *kubernetesClusterDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *kubernetesClusterDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.KubernetesClusterDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"Kubernetes cluster deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.KubernetesClusterDeploymentTargetCommunicationStyle},
		schemas.GetKubernetesClusterDeploymentTargetElementAttributeTypes(),
		schemas.FlattenKubernetesClusterDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.KubernetesClusterDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("KubernetesClusterDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
