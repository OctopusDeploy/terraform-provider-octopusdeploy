package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const azureWebAppDeploymentTargetDescription = "Azure web app deployment target"

type azureWebAppDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &azureWebAppDeploymentTargetResource{}
var _ resource.ResourceWithUpgradeState = &azureWebAppDeploymentTargetResource{}

func NewAzureWebAppDeploymentTargetResource() resource.Resource {
	return &azureWebAppDeploymentTargetResource{}
}

func (r *azureWebAppDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_web_app_deployment_target")
}

func (r *azureWebAppDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AzureWebAppDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *azureWebAppDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *azureWebAppDeploymentTargetResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: util.SdkStateUpgrader(schemas.AzureWebAppDeploymentTargetSchema{}.GetResourceSchema(), schemas.DropSdkDeploymentTargetOutputBlock),
	}
}

func (r *azureWebAppDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AzureWebAppDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, azureWebAppDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandAzureWebAppDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure web app deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureWebAppDeploymentTarget(ctx, &plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, azureWebAppDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureWebAppDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AzureWebAppDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, azureWebAppDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), azureWebAppDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureWebAppDeploymentTarget(ctx, &state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, azureWebAppDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureWebAppDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.AzureWebAppDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, azureWebAppDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandAzureWebAppDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure web app deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureWebAppDeploymentTarget(ctx, &plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, azureWebAppDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureWebAppDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AzureWebAppDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, azureWebAppDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Azure web app deployment target", err.Error())
		return
	}

	util.Deleted(ctx, azureWebAppDeploymentTargetDescription, state.ID.ValueString())
}

func (r *azureWebAppDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
