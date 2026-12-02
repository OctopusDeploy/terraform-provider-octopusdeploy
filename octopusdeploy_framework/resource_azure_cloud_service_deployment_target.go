package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const azureCloudServiceDeploymentTargetDescription = "Azure cloud service deployment target"

type azureCloudServiceDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &azureCloudServiceDeploymentTargetResource{}
var _ resource.ResourceWithUpgradeState = &azureCloudServiceDeploymentTargetResource{}

func NewAzureCloudServiceDeploymentTargetResource() resource.Resource {
	return &azureCloudServiceDeploymentTargetResource{}
}

func (r *azureCloudServiceDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_cloud_service_deployment_target")
}

func (r *azureCloudServiceDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AzureCloudServiceDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *azureCloudServiceDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *azureCloudServiceDeploymentTargetResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: util.SdkStateUpgrader(schemas.AzureCloudServiceDeploymentTargetSchema{}.GetResourceSchema(), schemas.DropSdkDeploymentTargetOutputBlock),
	}
}

func (r *azureCloudServiceDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AzureCloudServiceDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, azureCloudServiceDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandAzureCloudServiceDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure cloud service deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureCloudServiceDeploymentTarget(ctx, &plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, azureCloudServiceDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureCloudServiceDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AzureCloudServiceDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, azureCloudServiceDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), azureCloudServiceDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureCloudServiceDeploymentTarget(ctx, &state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, azureCloudServiceDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureCloudServiceDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.AzureCloudServiceDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, azureCloudServiceDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandAzureCloudServiceDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure cloud service deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureCloudServiceDeploymentTarget(ctx, &plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, azureCloudServiceDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureCloudServiceDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AzureCloudServiceDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, azureCloudServiceDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Azure cloud service deployment target", err.Error())
		return
	}

	util.Deleted(ctx, azureCloudServiceDeploymentTargetDescription, state.ID.ValueString())
}

func (r *azureCloudServiceDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
