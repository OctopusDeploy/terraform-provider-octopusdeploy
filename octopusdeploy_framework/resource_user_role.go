package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/userroles"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &userRoleResource{}

type userRoleResource struct {
	*Config
}

func NewUserRoleResource() resource.Resource {
	return &userRoleResource{}
}

func (r *userRoleResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.UserRoleResourceName)
}

func (r *userRoleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.UserRoleSchema{}.GetResourceSchema()
}

func (r *userRoleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *userRoleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.UserRoleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userRole, diags := expandUserRole(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, "user role", userRole)

	created, err := userroles.Add(r.Client, userRole)
	if err != nil {
		resp.Diagnostics.AddError("unable to create user role", err.Error())
		return
	}

	flattenPlannedUserRole(&plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Created(ctx, "user role", plan.ID.ValueString())
}

func (r *userRoleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.UserRoleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, "user role", state.ID.ValueString())

	userRole, err := userroles.GetByID(r.Client, state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "user role"); err != nil {
			resp.Diagnostics.AddError("unable to load user role", err.Error())
		}
		return
	}

	sdkState, diags := isSdkWrittenState(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if sdkState {
		state.Description = nullIfZeroString(state.Description)
	}

	flattenUserRole(&state, userRole)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Read(ctx, "user role", state.ID.ValueString())
}

func (r *userRoleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.UserRoleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userRole, diags := expandUserRole(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	userRole.ID = state.ID.ValueString()

	util.Update(ctx, "user role", userRole)

	updated, err := userroles.Update(r.Client, userRole)
	if err != nil {
		resp.Diagnostics.AddError("unable to update user role", err.Error())
		return
	}

	flattenPlannedUserRole(&plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)

	util.Updated(ctx, "user role", plan.ID.ValueString())
}

func (r *userRoleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.UserRoleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, "user role", state.ID.ValueString())

	if err := userroles.DeleteByID(r.Client, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete user role", err.Error())
		return
	}

	util.Deleted(ctx, "user role", state.ID.ValueString())
}

func (r *userRoleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(markFrameworkWrittenState(ctx, resp.Private)...)
}

// expandUserRole builds the user role to send from the plan, as the SDK resource did: unset permissions are sent as
// empty lists, and the computed descriptions only when known.
func expandUserRole(ctx context.Context, plan *schemas.UserRoleResourceModel) (*userroles.UserRole, diag.Diagnostics) {
	var diags diag.Diagnostics

	userRole := &userroles.UserRole{
		CanBeDeleted: plan.CanBeDeleted.ValueBool(),
		Description:  plan.Description.ValueString(),
		Name:         plan.Name.ValueString(),
	}

	userRole.GrantedSpacePermissions = []string{}
	if !plan.GrantedSpacePermissions.IsNull() && !plan.GrantedSpacePermissions.IsUnknown() {
		diags.Append(plan.GrantedSpacePermissions.ElementsAs(ctx, &userRole.GrantedSpacePermissions, false)...)
	}

	userRole.GrantedSystemPermissions = []string{}
	if !plan.GrantedSystemPermissions.IsNull() && !plan.GrantedSystemPermissions.IsUnknown() {
		diags.Append(plan.GrantedSystemPermissions.ElementsAs(ctx, &userRole.GrantedSystemPermissions, false)...)
	}

	userRole.SpacePermissionDescriptions = expandNonEmptyStringList(ctx, plan.SpacePermissionDescriptions, &diags)
	userRole.SupportedRestrictions = expandNonEmptyStringList(ctx, plan.SupportedRestrictions, &diags)
	userRole.SystemPermissionDescriptions = expandNonEmptyStringList(ctx, plan.SystemPermissionDescriptions, &diags)

	return userRole, diags
}

// expandNonEmptyStringList returns the list's values, or nil when it is null, unknown or empty.
func expandNonEmptyStringList(ctx context.Context, list types.List, diags *diag.Diagnostics) []string {
	if list.IsNull() || list.IsUnknown() || len(list.Elements()) == 0 {
		return nil
	}

	var values []string
	diags.Append(list.ElementsAs(ctx, &values, false)...)
	return values
}

// flattenPlannedUserRole copies a user role returned by create or update onto the plan. The server can ignore the
// permission and restriction lists it is sent (it never stores supported_restrictions), which the SDK accepted, so
// known planned lists are kept and the difference shows on the next refresh, as it did with the SDK.
func flattenPlannedUserRole(plan *schemas.UserRoleResourceModel, userRole *userroles.UserRole) {
	planned := *plan
	flattenUserRole(plan, userRole)

	if !planned.GrantedSpacePermissions.IsUnknown() {
		plan.GrantedSpacePermissions = planned.GrantedSpacePermissions
	}
	if !planned.GrantedSystemPermissions.IsUnknown() {
		plan.GrantedSystemPermissions = planned.GrantedSystemPermissions
	}
	if !planned.SupportedRestrictions.IsUnknown() {
		plan.SupportedRestrictions = planned.SupportedRestrictions
	}
}

// flattenUserRole copies a user role from the API onto the model. The model holds the plan or prior state, which
// decides whether an unconfigured optional attribute stays null.
func flattenUserRole(model *schemas.UserRoleResourceModel, userRole *userroles.UserRole) {
	model.ID = types.StringValue(userRole.GetID())
	model.CanBeDeleted = types.BoolValue(userRole.CanBeDeleted)
	model.Description = optionalString(userRole.Description, model.Description)
	model.GrantedSpacePermissions = optionalStringSet(userRole.GrantedSpacePermissions, model.GrantedSpacePermissions)
	model.GrantedSystemPermissions = optionalStringList(userRole.GrantedSystemPermissions, model.GrantedSystemPermissions)
	model.Name = types.StringValue(userRole.Name)
	model.SpacePermissionDescriptions = stringList(userRole.SpacePermissionDescriptions)
	model.SupportedRestrictions = optionalStringList(userRole.SupportedRestrictions, model.SupportedRestrictions)
	model.SystemPermissionDescriptions = stringList(userRole.SystemPermissionDescriptions)
}
