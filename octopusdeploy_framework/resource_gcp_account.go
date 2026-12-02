package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type gcpAccountResource struct {
	*Config
}

func NewGcpAccountResource() resource.Resource {
	return &gcpAccountResource{}
}

var _ resource.ResourceWithImportState = &gcpAccountResource{}

func (r *gcpAccountResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("gcp_account")
}

func (r *gcpAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.GcpAccountSchema{}.GetResourceSchema()
}

func (r *gcpAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *gcpAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.GcpAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "creating GCP account", map[string]interface{}{"name": plan.Name.ValueString()})

	account, err := expandGcpAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to create GCP account", err.Error())
		return
	}

	createdAccount, err := accounts.Add(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to create GCP account", err.Error())
		return
	}

	state := flattenGcpAccount(createdAccount.(*accounts.GoogleCloudPlatformAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *gcpAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.GcpAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := accounts.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "GCP account"); err != nil {
			resp.Diagnostics.AddError("unable to load GCP account", err.Error())
		}
		return
	}

	writtenBySDK, diags := accountStateWrittenBySDK(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if writtenBySDK {
		state.Description = nullIfEmptyString(state.Description)
	}

	newState := flattenGcpAccount(account.(*accounts.GoogleCloudPlatformAccount), state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *gcpAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.GcpAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating GCP account", map[string]interface{}{"id": plan.ID.ValueString()})

	account, err := expandGcpAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to update GCP account", err.Error())
		return
	}

	updatedAccount, err := accounts.Update(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to update GCP account", err.Error())
		return
	}

	state := flattenGcpAccount(updatedAccount.(*accounts.GoogleCloudPlatformAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *gcpAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.GcpAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := accounts.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete GCP account", err.Error())
	}
}

func (r *gcpAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func expandGcpAccount(model schemas.GcpAccountResourceModel) (*accounts.GoogleCloudPlatformAccount, error) {
	account, err := accounts.NewGoogleCloudPlatformAccount(model.Name.ValueString(), core.NewSensitiveValue(model.JsonKey.ValueString()))
	if err != nil {
		return nil, err
	}

	account.ID = model.ID.ValueString()
	account.Description = model.Description.ValueString()
	account.EnvironmentIDs = expandStringList(model.Environments)
	account.SpaceID = model.SpaceID.ValueString()
	account.TenantedDeploymentMode = core.TenantedDeploymentMode(model.TenantedDeploymentParticipation.ValueString())
	account.TenantTags = expandStringList(model.TenantTags)
	account.TenantIDs = expandStringList(model.Tenants)

	return account, nil
}

// flattenGcpAccount maps the account onto the model. The JSON key is never returned by the API, so it keeps the
// model's value.
func flattenGcpAccount(account *accounts.GoogleCloudPlatformAccount, model schemas.GcpAccountResourceModel) schemas.GcpAccountResourceModel {
	model.ID = types.StringValue(account.GetID())
	model.Description = flattenAccountOptionalString(account.GetDescription(), model.Description)
	model.Environments = flattenAccountStringList(account.GetEnvironmentIDs(), model.Environments)
	model.Name = types.StringValue(account.GetName())
	model.SpaceID = types.StringValue(account.GetSpaceID())
	model.TenantedDeploymentParticipation = types.StringValue(string(account.GetTenantedDeploymentMode()))
	model.Tenants = flattenAccountStringList(account.GetTenantIDs(), model.Tenants)
	model.TenantTags = flattenAccountStringList(account.GetTenantTags(), model.TenantTags)

	return model
}
