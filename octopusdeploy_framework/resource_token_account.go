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

type tokenAccountResource struct {
	*Config
}

func NewTokenAccountResource() resource.Resource {
	return &tokenAccountResource{}
}

var _ resource.ResourceWithImportState = &tokenAccountResource{}

func (r *tokenAccountResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("token_account")
}

func (r *tokenAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.TokenAccountSchema{}.GetResourceSchema()
}

func (r *tokenAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *tokenAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.TokenAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "creating token account", map[string]interface{}{"name": plan.Name.ValueString()})

	account, err := expandTokenAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to create token account", err.Error())
		return
	}

	createdAccount, err := accounts.Add(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to create token account", err.Error())
		return
	}

	state := flattenTokenAccount(createdAccount.(*accounts.TokenAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *tokenAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.TokenAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := accounts.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "token account"); err != nil {
			resp.Diagnostics.AddError("unable to load token account", err.Error())
		}
		return
	}

	writtenBySDK, diags := accountStateWrittenBySDK(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if writtenBySDK {
		state.Description = nullIfEmptyString(state.Description)
	}

	newState := flattenTokenAccount(account.(*accounts.TokenAccount), state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *tokenAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.TokenAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating token account", map[string]interface{}{"id": plan.ID.ValueString()})

	account, err := expandTokenAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to update token account", err.Error())
		return
	}

	updatedAccount, err := accounts.Update(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to update token account", err.Error())
		return
	}

	state := flattenTokenAccount(updatedAccount.(*accounts.TokenAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *tokenAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.TokenAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := accounts.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete token account", err.Error())
	}
}

func (r *tokenAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func expandTokenAccount(model schemas.TokenAccountResourceModel) (*accounts.TokenAccount, error) {
	account, err := accounts.NewTokenAccount(model.Name.ValueString(), core.NewSensitiveValue(model.Token.ValueString()))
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

// flattenTokenAccount maps the account onto the model. The token is never returned by the API, so it keeps the
// model's value.
func flattenTokenAccount(account *accounts.TokenAccount, model schemas.TokenAccountResourceModel) schemas.TokenAccountResourceModel {
	model.ID = types.StringValue(account.GetID())
	model.Description = flattenAccountOptionalString(account.GetDescription(), model.Description)
	model.Environments = flattenAccountStringList(account.GetEnvironmentIDs(), model.Environments)
	model.Name = types.StringValue(account.GetName())
	model.SpaceID = types.StringValue(account.GetSpaceID())
	model.TenantedDeploymentParticipation = types.StringValue(string(account.GetTenantedDeploymentMode()))
	model.Tenants = flattenAccountStringList(account.GetTenantIDs(), model.Tenants)
	model.TenantTags = flattenAccountStringList(account.TenantTags, model.TenantTags)

	return model
}
