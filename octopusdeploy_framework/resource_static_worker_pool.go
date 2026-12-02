package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workerpools"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &staticWorkerPoolResource{}

type staticWorkerPoolResource struct {
	*Config
}

func NewStaticWorkerPoolResource() resource.Resource {
	return &staticWorkerPoolResource{}
}

func (r *staticWorkerPoolResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.StaticWorkerPoolResourceName)
}

func (r *staticWorkerPoolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.StaticWorkerPoolSchema{}.GetResourceSchema()
}

func (r *staticWorkerPoolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *staticWorkerPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.WorkerPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workerPool := workerpools.NewStaticWorkerPool(plan.Name.ValueString())
	expandWorkerPool(&plan, workerPool)

	util.Create(ctx, "static worker pool", workerPool)

	created, err := workerpools.Add(r.Client, workerPool)
	if err != nil {
		resp.Diagnostics.AddError("unable to create static worker pool", err.Error())
		return
	}

	staticWorkerPool, ok := created.(*workerpools.StaticWorkerPool)
	if !ok {
		resp.Diagnostics.AddError("unable to create static worker pool", fmt.Sprintf("expected a static worker pool, got %T", created))
		return
	}

	flattenWorkerPool(&plan, staticWorkerPool)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Created(ctx, "static worker pool", plan.ID.ValueString())
}

func (r *staticWorkerPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.WorkerPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, "static worker pool", state.ID.ValueString())

	workerPool, err := workerpools.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "static worker pool"); err != nil {
			resp.Diagnostics.AddError("unable to load static worker pool", err.Error())
		}
		return
	}

	staticWorkerPool, ok := workerPool.(*workerpools.StaticWorkerPool)
	if !ok {
		resp.Diagnostics.AddError("unable to load static worker pool", fmt.Sprintf("worker pool %s is not a static worker pool", state.ID.ValueString()))
		return
	}

	sdkState, diags := isSdkWrittenState(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if sdkState {
		normaliseSdkWorkerPoolState(&state)
	}

	flattenWorkerPool(&state, staticWorkerPool)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Read(ctx, "static worker pool", state.ID.ValueString())
}

func (r *staticWorkerPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.WorkerPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workerPool := workerpools.NewStaticWorkerPool(plan.Name.ValueString())
	workerPool.ID = state.ID.ValueString()
	expandWorkerPool(&plan, workerPool)

	util.Update(ctx, "static worker pool", workerPool)

	updated, err := workerpools.Update(r.Client, workerPool)
	if err != nil {
		resp.Diagnostics.AddError("unable to update static worker pool", err.Error())
		return
	}

	staticWorkerPool, ok := updated.(*workerpools.StaticWorkerPool)
	if !ok {
		resp.Diagnostics.AddError("unable to update static worker pool", fmt.Sprintf("expected a static worker pool, got %T", updated))
		return
	}

	flattenWorkerPool(&plan, staticWorkerPool)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Updated(ctx, "static worker pool", plan.ID.ValueString())
}

func (r *staticWorkerPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.WorkerPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, "static worker pool", state.ID.ValueString())

	if err := workerpools.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete static worker pool", err.Error())
		return
	}

	util.Deleted(ctx, "static worker pool", state.ID.ValueString())
}

func (r *staticWorkerPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importWorkerPoolState(ctx, req, resp)
}

// importWorkerPoolState imports a worker pool by ID. is_default starts out known, so it holds the server's value after
// import, as it did with the SDK.
func importWorkerPoolState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("is_default"), types.BoolValue(false))...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)
}

// expandWorkerPool copies the planned attributes onto a worker pool, as the SDK resource did.
func expandWorkerPool(plan *schemas.WorkerPoolResourceModel, workerPool workerpools.IWorkerPool) {
	workerPool.SetCanAddWorkers(plan.CanAddWorkers.ValueBool())
	workerPool.SetDescription(plan.Description.ValueString())
	workerPool.SetIsDefault(plan.IsDefault.ValueBool())
	workerPool.SetSortOrder(int(plan.SortOrder.ValueInt64()))
	workerPool.SetSpaceID(plan.SpaceID.ValueString())
}

// flattenWorkerPool copies a worker pool from the API onto the model. The model holds the plan or prior state, which
// decides whether an unconfigured optional attribute stays null.
func flattenWorkerPool(model *schemas.WorkerPoolResourceModel, workerPool workerpools.IWorkerPool) {
	model.ID = types.StringValue(workerPool.GetID())
	model.CanAddWorkers = types.BoolValue(workerPool.GetCanAddWorkers())
	model.Description = optionalString(workerPool.GetDescription(), model.Description)
	model.IsDefault = optionalBool(workerPool.GetIsDefault(), model.IsDefault)
	model.Name = types.StringValue(workerPool.GetName())
	model.SortOrder = types.Int64Value(int64(workerPool.GetSortOrder()))
	model.SpaceID = types.StringValue(workerPool.GetSpaceID())
}

// normaliseSdkWorkerPoolState treats the zero values the SDK stored for unconfigured attributes as null.
func normaliseSdkWorkerPoolState(state *schemas.WorkerPoolResourceModel) {
	state.Description = nullIfZeroString(state.Description)
	state.IsDefault = nullIfZeroBool(state.IsDefault)
}
