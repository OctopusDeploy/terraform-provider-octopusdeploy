package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProcessTemplateShareResource{}
var _ resource.ResourceWithValidateConfig = &platformHubProcessTemplateShareResource{}

type platformHubProcessTemplateShareResource struct {
	*Config
}

func NewPlatformHubProcessTemplateShareResource() resource.Resource {
	return &platformHubProcessTemplateShareResource{}
}

func (r *platformHubProcessTemplateShareResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProcessTemplateShareResourceName)
}

func (r *platformHubProcessTemplateShareResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProcessTemplateShareSchema{}.GetResourceSchema()
}

func (r *platformHubProcessTemplateShareResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProcessTemplateShareResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config schemas.PlatformHubProcessTemplateShareModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The server ignores the spaces when sharing with all of them.
	if config.ShareWithAllSpaces.ValueBool() && !config.SpaceIDs.IsUnknown() && len(config.SpaceIDs.Elements()) > 0 {
		resp.Diagnostics.AddAttributeError(path.Root("space_ids"), "Conflicting sharing settings",
			"Set either space_ids or share_with_all_spaces, not both.")
	}
}

func (r *platformHubProcessTemplateShareResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import the sharing of a Platform Hub process template with <git_ref>:<slug>, such as main:my-template. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
}

func (r *platformHubProcessTemplateShareResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProcessTemplateShareModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.share(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProcessTemplateShareResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProcessTemplateShareModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	sharing, err := platformhubprocesstemplates.GetSharingConfiguration(r.Client, state.Slug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Process template %q", state.Slug.ValueString())) {
			resp.Diagnostics.AddError("Error reading the sharing of Platform Hub process template", err.Error())
		}
		return
	}

	state.ID = state.Slug
	state.SpaceIDs = util.BuildStringSetOrEmpty(sharing.IndividuallySharedSpaceIDs)
	state.ShareWithAllSpaces = types.BoolValue(sharing.SharedToAllSpaces)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProcessTemplateShareResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.PlatformHubProcessTemplateShareModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.share(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProcessTemplateShareResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProcessTemplateShareModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := platformhubprocesstemplates.ShareWithSpaces(r.Client, platformhubprocesstemplates.Share{
		GitRef: state.GitRef.ValueString(),
		Slug:   state.Slug.ValueString(),
	})
	if isNotFound(err) {
		resp.Diagnostics.AddWarning("Platform Hub process template is still shared",
			fmt.Sprintf("Process template %q is no longer on %q, so Octopus cannot unshare it. Its published versions stay shared.",
				state.Slug.ValueString(), state.GitRef.ValueString()))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error unsharing Platform Hub process template", err.Error())
	}
}

func (r *platformHubProcessTemplateShareResource) share(ctx context.Context, model *schemas.PlatformHubProcessTemplateShareModel) diag.Diagnostics {
	spaceIDs, diags := util.SetToStringArray(ctx, model.SpaceIDs)
	if diags.HasError() {
		return diags
	}

	result, err := platformhubprocesstemplates.ShareWithSpaces(r.Client, platformhubprocesstemplates.Share{
		GitRef:                     model.GitRef.ValueString(),
		Slug:                       model.Slug.ValueString(),
		IndividuallySharedSpaceIDs: spaceIDs,
		ShareToAllSpaces:           model.ShareWithAllSpaces.ValueBool(),
	})
	if err != nil {
		diags.AddError("Error sharing Platform Hub process template", err.Error())
		return diags
	}

	model.ID = model.Slug
	model.SpaceIDs = util.BuildStringSetOrEmpty(result.IndividuallySharedSpaceIDs)
	model.ShareWithAllSpaces = types.BoolValue(result.SharedToAllSpaces)
	return diags
}
