package octopusdeploy_framework

import (
	"context"
	"fmt"
	"net/url"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const pollingTentacleWorkerDescription = "polling tentacle worker"

type pollingTentacleWorkerResource struct {
	*Config
}

func NewPollingTentacleWorkerResource() resource.Resource {
	return &pollingTentacleWorkerResource{}
}

var _ resource.ResourceWithImportState = &pollingTentacleWorkerResource{}

func (r *pollingTentacleWorkerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PollingTentacleWorkerResourceName)
}

func (r *pollingTentacleWorkerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PollingTentacleWorkerSchema{}.GetResourceSchema()
}

func (r *pollingTentacleWorkerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *pollingTentacleWorkerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *pollingTentacleWorkerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PollingTentacleWorkerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	worker, diags := expandPollingTentacleWorker(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, pollingTentacleWorkerDescription, worker.Name)

	created, err := workers.Add(r.Config.Client, worker)
	if err != nil {
		resp.Diagnostics.AddError("unable to create polling tentacle worker", err.Error())
		return
	}

	resp.Diagnostics.Append(flattenPollingTentacleWorker(ctx, &plan, created)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, pollingTentacleWorkerDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pollingTentacleWorkerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PollingTentacleWorkerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, pollingTentacleWorkerDescription, state.ID.ValueString())

	worker, err := workers.GetByID(r.Config.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, &state, err, pollingTentacleWorkerDescription); err != nil {
			resp.Diagnostics.AddError("unable to load polling tentacle worker", err.Error())
		}
		return
	}

	resp.Diagnostics.Append(flattenPollingTentacleWorker(ctx, &state, worker)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, pollingTentacleWorkerDescription, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pollingTentacleWorkerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PollingTentacleWorkerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	worker, diags := expandPollingTentacleWorker(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	worker.ID = state.ID.ValueString()

	util.Update(ctx, pollingTentacleWorkerDescription, worker.ID)

	updated, err := workers.Update(r.Config.Client, worker)
	if err != nil {
		resp.Diagnostics.AddError("unable to update polling tentacle worker", err.Error())
		return
	}

	resp.Diagnostics.Append(flattenPollingTentacleWorker(ctx, &plan, updated)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, pollingTentacleWorkerDescription, plan.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pollingTentacleWorkerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PollingTentacleWorkerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, pollingTentacleWorkerDescription, state.ID.ValueString())

	if err := workers.DeleteByID(r.Config.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete polling tentacle worker", err.Error())
		return
	}

	util.Deleted(ctx, pollingTentacleWorkerDescription, state.ID.ValueString())
}

func expandPollingTentacleWorker(ctx context.Context, model *schemas.PollingTentacleWorkerResourceModel) (*machines.Worker, diag.Diagnostics) {
	var diags diag.Diagnostics

	uri, err := url.Parse(model.Uri.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("uri"), "invalid polling subscription URI", err.Error())
		return nil, diags
	}

	endpoint := machines.NewPollingTentacleEndpoint(uri, model.Thumbprint.ValueString())
	// The server resets upgrade locking when the details are left out.
	endpoint.TentacleVersionDetails = &machines.TentacleVersionDetails{UpgradeLocked: model.UpgradeLocked.ValueBool()}

	worker := machines.NewWorker(model.Name.ValueString(), endpoint)
	worker.SpaceID = model.SpaceID.ValueString()
	worker.IsDisabled = model.IsDisabled.ValueBool()
	worker.MachinePolicyID = model.MachinePolicyID.ValueString()

	var workerPoolIDs []string
	diags.Append(model.WorkerPoolIDs.ElementsAs(ctx, &workerPoolIDs, false)...)
	worker.WorkerPoolIDs = workerPoolIDs

	return worker, diags
}

// flattenPollingTentacleWorker writes an API worker into the model, which holds the plan or the prior state. It
// reports an error for a worker of another type, such as an import of the wrong ID.
func flattenPollingTentacleWorker(ctx context.Context, model *schemas.PollingTentacleWorkerResourceModel, worker *machines.Worker) diag.Diagnostics {
	var diags diag.Diagnostics

	endpoint, ok := worker.Endpoint.(*machines.PollingTentacleEndpoint)
	if !ok || endpoint == nil {
		style := ""
		if worker.Endpoint != nil {
			style = worker.Endpoint.GetCommunicationStyle()
		}
		diags.AddError("unable to load polling tentacle worker", fmt.Sprintf("worker %s is a %s worker, not a polling tentacle (TentacleActive) worker", worker.GetID(), style))
		return diags
	}

	model.ID = types.StringValue(worker.GetID())
	model.SpaceID = types.StringValue(worker.SpaceID)
	model.Name = types.StringValue(worker.Name)
	model.IsDisabled = types.BoolValue(worker.IsDisabled)
	model.MachinePolicyID = types.StringValue(worker.MachinePolicyID)
	model.Thumbprint = types.StringValue(endpoint.Thumbprint)
	model.Uri = schemas.TentacleURLValue(model.Uri, endpoint.URI)
	model.UpgradeLocked = types.BoolValue(endpoint.TentacleVersionDetails != nil && endpoint.TentacleVersionDetails.UpgradeLocked)

	workerPoolIDs, d := types.SetValueFrom(ctx, types.StringType, worker.WorkerPoolIDs)
	diags.Append(d...)
	model.WorkerPoolIDs = workerPoolIDs

	return diags
}
