package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type awsEcsClusterDeploymentTargetsDataSource struct {
	*Config
}

func NewAwsEcsClusterDeploymentTargetsDataSource() datasource.DataSource {
	return &awsEcsClusterDeploymentTargetsDataSource{}
}

func (*awsEcsClusterDeploymentTargetsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("aws_ecs_cluster_deployment_targets")
}

func (*awsEcsClusterDeploymentTargetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.AwsEcsClusterDeploymentTargetSchema{}.GetDatasourceSchema()
}

func (d *awsEcsClusterDeploymentTargetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *awsEcsClusterDeploymentTargetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.AwsEcsClusterDeploymentTargetsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targets, diags := readDeploymentTargetsList(
		ctx,
		d.Config,
		"AWS ECS cluster deployment targets",
		data.DeploymentTargetsQueryModel,
		[]string{schemas.AwsEcsClusterDeploymentTargetCommunicationStyle},
		schemas.GetAwsEcsClusterDeploymentTargetElementAttributeTypes(),
		schemas.FlattenAwsEcsClusterDeploymentTargetElement,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.AwsEcsClusterDeploymentTargets = targets
	data.ID = deploymentTargetsDataSourceID("AwsEcsClusterDeploymentTargets")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
