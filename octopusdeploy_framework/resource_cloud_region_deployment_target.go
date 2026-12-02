package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const cloudRegionDeploymentTargetDescription = "cloud region deployment target"

type cloudRegionDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &cloudRegionDeploymentTargetResource{}
var _ resource.ResourceWithUpgradeState = &cloudRegionDeploymentTargetResource{}

func NewCloudRegionDeploymentTargetResource() resource.Resource {
	return &cloudRegionDeploymentTargetResource{}
}

func (r *cloudRegionDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("cloud_region_deployment_target")
}

func (r *cloudRegionDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.CloudRegionDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *cloudRegionDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *cloudRegionDeploymentTargetResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: util.SdkStateUpgrader(schemas.CloudRegionDeploymentTargetSchema{}.GetResourceSchema(), schemas.DropSdkDeploymentTargetOutputBlock),
	}
}

func (r *cloudRegionDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.CloudRegionDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, cloudRegionDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandCloudRegionDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create cloud region deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenCloudRegionDeploymentTarget(ctx, &plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, cloudRegionDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cloudRegionDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.CloudRegionDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, cloudRegionDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), cloudRegionDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenCloudRegionDeploymentTarget(ctx, &state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, cloudRegionDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *cloudRegionDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.CloudRegionDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, cloudRegionDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandCloudRegionDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update cloud region deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenCloudRegionDeploymentTarget(ctx, &plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, cloudRegionDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cloudRegionDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.CloudRegionDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, cloudRegionDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete cloud region deployment target", err.Error())
		return
	}

	util.Deleted(ctx, cloudRegionDeploymentTargetDescription, state.ID.ValueString())
}

func (r *cloudRegionDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
