package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const kubernetesAgentDeploymentTargetDescription = "Kubernetes agent deployment target"

// The SDK resource had no computed blocks and never stored zero values for unset optional attributes, so its state is
// read as is (schema version 0) and needs no upgrade.
type kubernetesAgentDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &kubernetesAgentDeploymentTargetResource{}

func NewKubernetesAgentDeploymentTargetResource() resource.Resource {
	return &kubernetesAgentDeploymentTargetResource{}
}

func (r *kubernetesAgentDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("kubernetes_agent_deployment_target")
}

func (r *kubernetesAgentDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.KubernetesAgentDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *kubernetesAgentDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *kubernetesAgentDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.KubernetesAgentDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, kubernetesAgentDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandKubernetesAgentDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create Kubernetes agent deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenKubernetesAgentDeploymentTarget(&plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, kubernetesAgentDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *kubernetesAgentDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.KubernetesAgentDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, kubernetesAgentDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), kubernetesAgentDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenKubernetesAgentDeploymentTarget(&state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, kubernetesAgentDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *kubernetesAgentDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.KubernetesAgentDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, kubernetesAgentDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandKubernetesAgentDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Kubernetes agent deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenKubernetesAgentDeploymentTarget(&plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, kubernetesAgentDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *kubernetesAgentDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.KubernetesAgentDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, kubernetesAgentDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Kubernetes agent deployment target", err.Error())
		return
	}

	util.Deleted(ctx, kubernetesAgentDeploymentTargetDescription, state.ID.ValueString())
}

func (r *kubernetesAgentDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
