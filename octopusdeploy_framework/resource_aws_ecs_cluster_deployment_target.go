package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const awsEcsClusterDeploymentTargetDescription = "AWS ECS cluster deployment target"

type awsEcsClusterDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &awsEcsClusterDeploymentTargetResource{}

func NewAwsEcsClusterDeploymentTargetResource() resource.Resource {
	return &awsEcsClusterDeploymentTargetResource{}
}

func (r *awsEcsClusterDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("aws_ecs_cluster_deployment_target")
}

func (r *awsEcsClusterDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AwsEcsClusterDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *awsEcsClusterDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *awsEcsClusterDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AwsEcsClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, awsEcsClusterDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandAwsEcsClusterDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create AWS ECS cluster deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAwsEcsClusterDeploymentTarget(&plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, awsEcsClusterDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *awsEcsClusterDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AwsEcsClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, awsEcsClusterDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), awsEcsClusterDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAwsEcsClusterDeploymentTarget(&state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, awsEcsClusterDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *awsEcsClusterDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.AwsEcsClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, awsEcsClusterDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandAwsEcsClusterDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update AWS ECS cluster deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAwsEcsClusterDeploymentTarget(&plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, awsEcsClusterDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *awsEcsClusterDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AwsEcsClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, awsEcsClusterDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete AWS ECS cluster deployment target", err.Error())
		return
	}

	util.Deleted(ctx, awsEcsClusterDeploymentTargetDescription, state.ID.ValueString())
}

func (r *awsEcsClusterDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
