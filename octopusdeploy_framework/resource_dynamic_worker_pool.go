package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workerpools"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &dynamicWorkerPoolResource{}

type dynamicWorkerPoolResource struct {
	*Config
}

func NewDynamicWorkerPoolResource() resource.Resource {
	return &dynamicWorkerPoolResource{}
}

func (r *dynamicWorkerPoolResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.DynamicWorkerPoolResourceName)
}

func (r *dynamicWorkerPoolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.DynamicWorkerPoolSchema{}.GetResourceSchema()
}

func (r *dynamicWorkerPoolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *dynamicWorkerPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.DynamicWorkerPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workerPool := workerpools.NewDynamicWorkerPool(plan.Name.ValueString(), plan.WorkerType.ValueString())
	expandWorkerPool(&plan.WorkerPoolResourceModel, workerPool)

	util.Create(ctx, "dynamic worker pool", workerPool)

	created, err := workerpools.Add(r.Client, workerPool)
	if err != nil {
		resp.Diagnostics.AddError("unable to create dynamic worker pool", err.Error())
		return
	}

	dynamicWorkerPool, ok := created.(*workerpools.DynamicWorkerPool)
	if !ok {
		resp.Diagnostics.AddError("unable to create dynamic worker pool", fmt.Sprintf("expected a dynamic worker pool, got %T", created))
		return
	}

	flattenDynamicWorkerPool(&plan, dynamicWorkerPool)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Created(ctx, "dynamic worker pool", plan.ID.ValueString())
}

func (r *dynamicWorkerPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.DynamicWorkerPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, "dynamic worker pool", state.ID.ValueString())

	workerPool, err := workerpools.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "dynamic worker pool"); err != nil {
			resp.Diagnostics.AddError("unable to load dynamic worker pool", err.Error())
		}
		return
	}

	dynamicWorkerPool, ok := workerPool.(*workerpools.DynamicWorkerPool)
	if !ok {
		resp.Diagnostics.AddError("unable to load dynamic worker pool", fmt.Sprintf("worker pool %s is not a dynamic worker pool", state.ID.ValueString()))
		return
	}

	sdkState, diags := isSdkWrittenState(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if sdkState {
		normaliseSdkWorkerPoolState(&state.WorkerPoolResourceModel)
	}

	flattenDynamicWorkerPool(&state, dynamicWorkerPool)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Read(ctx, "dynamic worker pool", state.ID.ValueString())
}

func (r *dynamicWorkerPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.DynamicWorkerPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workerPool := workerpools.NewDynamicWorkerPool(plan.Name.ValueString(), plan.WorkerType.ValueString())
	workerPool.ID = state.ID.ValueString()
	expandWorkerPool(&plan.WorkerPoolResourceModel, workerPool)

	util.Update(ctx, "dynamic worker pool", workerPool)

	updated, err := workerpools.Update(r.Client, workerPool)
	if err != nil {
		resp.Diagnostics.AddError("unable to update dynamic worker pool", err.Error())
		return
	}

	dynamicWorkerPool, ok := updated.(*workerpools.DynamicWorkerPool)
	if !ok {
		resp.Diagnostics.AddError("unable to update dynamic worker pool", fmt.Sprintf("expected a dynamic worker pool, got %T", updated))
		return
	}

	flattenDynamicWorkerPool(&plan, dynamicWorkerPool)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Updated(ctx, "dynamic worker pool", plan.ID.ValueString())
}

func (r *dynamicWorkerPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.DynamicWorkerPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, "dynamic worker pool", state.ID.ValueString())

	if err := workerpools.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete dynamic worker pool", err.Error())
		return
	}

	util.Deleted(ctx, "dynamic worker pool", state.ID.ValueString())
}

func (r *dynamicWorkerPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importWorkerPoolState(ctx, req, resp)
}

func flattenDynamicWorkerPool(model *schemas.DynamicWorkerPoolResourceModel, workerPool *workerpools.DynamicWorkerPool) {
	flattenWorkerPool(&model.WorkerPoolResourceModel, workerPool)
	model.WorkerType = types.StringValue(workerPool.WorkerType)
}
