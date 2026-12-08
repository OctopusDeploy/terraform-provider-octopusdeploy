package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const listeningTentacleDeploymentTargetDescription = "listening tentacle deployment target"

type listeningTentacleDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &listeningTentacleDeploymentTargetResource{}

func NewListeningTentacleDeploymentTargetResource() resource.Resource {
	return &listeningTentacleDeploymentTargetResource{}
}

func (r *listeningTentacleDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("listening_tentacle_deployment_target")
}

func (r *listeningTentacleDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ListeningTentacleDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *listeningTentacleDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *listeningTentacleDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.ListeningTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, listeningTentacleDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandListeningTentacleDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create listening tentacle deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenListeningTentacleDeploymentTarget(&plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, listeningTentacleDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(util.MarkFrameworkWrittenState(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *listeningTentacleDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.ListeningTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, listeningTentacleDeploymentTargetDescription, state.ID.ValueString())

	resp.Diagnostics.Append(dropSdkWrittenBlocks(ctx, req.Private, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), listeningTentacleDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenListeningTentacleDeploymentTarget(&state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, listeningTentacleDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(util.MarkFrameworkWrittenState(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *listeningTentacleDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.ListeningTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, listeningTentacleDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandListeningTentacleDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	// The server resets upgrade locking when the details are left out, so send back what the server has when
	// tentacle_version_details is not configured.
	if endpoint, ok := deploymentTarget.Endpoint.(*machines.ListeningTentacleEndpoint); ok && endpoint.TentacleVersionDetails == nil {
		existing, err := machines.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("unable to load listening tentacle deployment target", err.Error())
			return
		}
		if existingEndpoint, err := machines.ToEndpointResource(existing.Endpoint); err == nil {
			endpoint.TentacleVersionDetails = existingEndpoint.TentacleVersionDetails
		}
	}

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update listening tentacle deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenListeningTentacleDeploymentTarget(&plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, listeningTentacleDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(util.MarkFrameworkWrittenState(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *listeningTentacleDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.ListeningTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, listeningTentacleDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete listening tentacle deployment target", err.Error())
		return
	}

	util.Deleted(ctx, listeningTentacleDeploymentTargetDescription, state.ID.ValueString())
}

func (r *listeningTentacleDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
