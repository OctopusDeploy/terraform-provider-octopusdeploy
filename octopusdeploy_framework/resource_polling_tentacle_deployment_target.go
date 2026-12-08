package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const pollingTentacleDeploymentTargetDescription = "polling tentacle deployment target"

type pollingTentacleDeploymentTargetResource struct {
	*Config
}

var _ resource.ResourceWithImportState = &pollingTentacleDeploymentTargetResource{}

func NewPollingTentacleDeploymentTargetResource() resource.Resource {
	return &pollingTentacleDeploymentTargetResource{}
}

func (r *pollingTentacleDeploymentTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("polling_tentacle_deployment_target")
}

func (r *pollingTentacleDeploymentTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PollingTentacleDeploymentTargetSchema{}.GetResourceSchema()
}

func (r *pollingTentacleDeploymentTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *pollingTentacleDeploymentTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PollingTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, pollingTentacleDeploymentTargetDescription, plan.Name.ValueString())

	created, err := machines.Add(r.Client, schemas.ExpandPollingTentacleDeploymentTarget(plan))
	if err != nil {
		resp.Diagnostics.AddError("unable to create polling tentacle deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenPollingTentacleDeploymentTarget(ctx, &plan, created, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, pollingTentacleDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(util.MarkFrameworkWrittenState(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pollingTentacleDeploymentTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PollingTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, pollingTentacleDeploymentTargetDescription, state.ID.ValueString())

	resp.Diagnostics.Append(dropSdkWrittenBlocks(ctx, req.Private, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deploymentTarget := readDeploymentTarget(ctx, r.Config, resp, state, state.SpaceID.ValueString(), pollingTentacleDeploymentTargetDescription)
	if deploymentTarget == nil {
		return
	}

	resp.Diagnostics.Append(schemas.FlattenPollingTentacleDeploymentTarget(ctx, &state, deploymentTarget, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, pollingTentacleDeploymentTargetDescription, state.ID.ValueString())
	resp.Diagnostics.Append(util.MarkFrameworkWrittenState(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pollingTentacleDeploymentTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PollingTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Update(ctx, pollingTentacleDeploymentTargetDescription, state.ID.ValueString())

	deploymentTarget := schemas.ExpandPollingTentacleDeploymentTarget(plan)
	deploymentTarget.ID = state.ID.ValueString()

	// The server resets upgrade locking when the details are left out, so send back what the server has when
	// tentacle_version_details is not configured.
	if endpoint, ok := deploymentTarget.Endpoint.(*machines.PollingTentacleEndpoint); ok && endpoint.TentacleVersionDetails == nil {
		existing, err := machines.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("unable to load polling tentacle deployment target", err.Error())
			return
		}
		if existingEndpoint, err := machines.ToEndpointResource(existing.Endpoint); err == nil {
			endpoint.TentacleVersionDetails = existingEndpoint.TentacleVersionDetails
		}
	}

	updated, err := machines.Update(r.Client, deploymentTarget)
	if err != nil {
		resp.Diagnostics.AddError("unable to update polling tentacle deployment target", err.Error())
		return
	}

	resp.Diagnostics.Append(schemas.FlattenPollingTentacleDeploymentTarget(ctx, &plan, updated, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, pollingTentacleDeploymentTargetDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(util.MarkFrameworkWrittenState(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pollingTentacleDeploymentTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PollingTentacleDeploymentTargetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, pollingTentacleDeploymentTargetDescription, state.ID.ValueString())

	if err := machines.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete polling tentacle deployment target", err.Error())
		return
	}

	util.Deleted(ctx, pollingTentacleDeploymentTargetDescription, state.ID.ValueString())
}

func (r *pollingTentacleDeploymentTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
