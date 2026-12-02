package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const kubernetesClusterDeploymentTargetDescription = "Kubernetes cluster deployment target"

type kubernetesClusterDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &kubernetesClusterDeploymentTargetResource{}
var _ resource.ResourceWithUpgradeState = &kubernetesClusterDeploymentTargetResource{}
var _ resource.ResourceWithConfigValidators = &kubernetesClusterDeploymentTargetResource{}

func NewKubernetesClusterDeploymentTargetResource() resource.Resource {
	return &kubernetesClusterDeploymentTargetResource{}
}

func (r *kubernetesClusterDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("kubernetes_cluster_deployment_target")
}

func (r *kubernetesClusterDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.KubernetesClusterDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *kubernetesClusterDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *kubernetesClusterDeploymentTargetResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{schemas.KubernetesClusterAuthenticationValidator{}}
}

func (r *kubernetesClusterDeploymentTargetResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: util.SdkStateUpgrader(schemas.KubernetesClusterDeploymentTargetSchema{}.GetResourceSchema(), schemas.DropSdkKubernetesClusterDeploymentTargetBlock),
	}
}

func (r *kubernetesClusterDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.KubernetesClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, kubernetesClusterDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandKubernetesClusterDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create Kubernetes cluster deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenKubernetesClusterDeploymentTarget(ctx, &plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, kubernetesClusterDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *kubernetesClusterDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.KubernetesClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, kubernetesClusterDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), kubernetesClusterDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenKubernetesClusterDeploymentTarget(ctx, &state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, kubernetesClusterDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *kubernetesClusterDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.KubernetesClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, kubernetesClusterDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandKubernetesClusterDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Kubernetes cluster deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenKubernetesClusterDeploymentTarget(ctx, &plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, kubernetesClusterDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *kubernetesClusterDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.KubernetesClusterDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, kubernetesClusterDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Kubernetes cluster deployment target", err.Error())
		return
	}

	util.Deleted(ctx, kubernetesClusterDeploymentTargetDescription, state.ID.ValueString())
}

func (r *kubernetesClusterDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
