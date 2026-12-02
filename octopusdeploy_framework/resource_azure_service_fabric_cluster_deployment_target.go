package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const azureServiceFabricClusterDeploymentTargetDescription = "Azure service fabric cluster deployment target"

type azureServiceFabricClusterDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &azureServiceFabricClusterDeploymentTargetResource{}
var _ resource.ResourceWithUpgradeState = &azureServiceFabricClusterDeploymentTargetResource{}

func NewAzureServiceFabricClusterDeploymentTargetResource() resource.Resource {
	return &azureServiceFabricClusterDeploymentTargetResource{}
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_service_fabric_cluster_deployment_target")
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AzureServiceFabricClusterDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *azureServiceFabricClusterDeploymentTargetResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: util.SdkStateUpgrader(schemas.AzureServiceFabricClusterDeploymentTargetSchema{}.GetResourceSchema(), schemas.DropSdkDeploymentTargetOutputBlock),
	}
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AzureServiceFabricClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, azureServiceFabricClusterDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandAzureServiceFabricClusterDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure service fabric cluster deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureServiceFabricClusterDeploymentTarget(ctx, &plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, azureServiceFabricClusterDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AzureServiceFabricClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, azureServiceFabricClusterDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), azureServiceFabricClusterDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureServiceFabricClusterDeploymentTarget(ctx, &state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, azureServiceFabricClusterDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.AzureServiceFabricClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, azureServiceFabricClusterDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandAzureServiceFabricClusterDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure service fabric cluster deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenAzureServiceFabricClusterDeploymentTarget(ctx, &plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, azureServiceFabricClusterDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureServiceFabricClusterDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AzureServiceFabricClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, azureServiceFabricClusterDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Azure service fabric cluster deployment target", err.Error())
		return
	}

	util.Deleted(ctx, azureServiceFabricClusterDeploymentTargetDescription, state.ID.ValueString())
}

func (r *azureServiceFabricClusterDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
