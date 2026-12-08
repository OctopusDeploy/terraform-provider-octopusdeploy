package octopusdeploy_framework

import (
	"context"
	"fmt"
	"reflect"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateChannelResource{}

type platformHubProjectTemplateChannelResource struct {
	*Config
}

func NewPlatformHubProjectTemplateChannelResource() resource.Resource {
	return &platformHubProjectTemplateChannelResource{}
}

func (r *platformHubProjectTemplateChannelResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateChannelResourceName)
}

func (r *platformHubProjectTemplateChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateChannelSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateChannelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
	if r.Config != nil {
		resp.Diagnostics.Append(r.Config.EnsureResourceCompatibilityByFeature(schemas.PlatformHubProjectTemplateChannelResourceName, schemas.ProjectTemplateLifecyclesFeatureToggle)...)
	}
}

func (r *platformHubProjectTemplateChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importPlatformHubProjectTemplateChild(ctx, req, resp, "a Platform Hub project template channel")
}

func (r *platformHubProjectTemplateChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	channel := &platformhubprojecttemplates.Channel{}
	resp.Diagnostics.Append(platformHubProjectTemplateChannelFromModel(ctx, plan, channel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	created, err := platformhubprojecttemplates.AddChannel(r.Client, channel, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub project template channel", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	setPlatformHubProjectTemplateChannel(&plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	channel, err := platformhubprojecttemplates.GetChannel(r.Client, state.GitRef.ValueString(), state.TemplateSlug.ValueString(), state.Slug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Channel %q of project template %q on %q", state.Slug.ValueString(), state.TemplateSlug.ValueString(), state.GitRef.ValueString())) {
			resp.Diagnostics.AddError("Error reading Platform Hub project template channel", err.Error())
		}
		return
	}

	setPlatformHubProjectTemplateChannel(&state, channel)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProjectTemplateChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Slug = state.Slug
	unchanged := plan
	unchanged.ChangeDescription = state.ChangeDescription
	// Another branch replaces the resource, so git_ref can only differ here in how the same branch is written.
	unchanged.GitRef = state.GitRef
	unchanged.ID = state.ID
	if reflect.DeepEqual(unchanged, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	// Read the channel first, so the rules this resource does not support are kept. Lock before the read so another
	// write to the branch can't land between the read and the update.
	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	channel, err := platformhubprojecttemplates.GetChannel(r.Client, plan.GitRef.ValueString(), plan.TemplateSlug.ValueString(), state.Slug.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading Platform Hub project template channel before updating it", err.Error())
		return
	}
	resp.Diagnostics.Append(platformHubProjectTemplateChannelFromModel(ctx, plan, channel)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := platformhubprojecttemplates.UpdateChannel(r.Client, channel, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub project template channel", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	setPlatformHubProjectTemplateChannel(&plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	err := platformhubprojecttemplates.DeleteChannel(r.Client, gitRef, state.TemplateSlug.ValueString(), state.Slug.ValueString(), "")
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Platform Hub project template channel", platformHubGitWriteError(gitRef, err))
	}
}

// platformHubProjectTemplateChannelFromModel sets the configured fields on channel, keeping its other fields.
func platformHubProjectTemplateChannelFromModel(ctx context.Context, model schemas.PlatformHubProjectTemplateChannelModel, channel *platformhubprojecttemplates.Channel) diag.Diagnostics {
	tenantTags, diags := util.SetToStringArray(ctx, model.TenantTags)
	channel.GitRef = model.GitRef.ValueString()
	channel.ProjectTemplateSlug = model.TemplateSlug.ValueString()
	channel.Name = model.Name.ValueString()
	if !model.Slug.IsUnknown() && !model.Slug.IsNull() {
		channel.Slug = model.Slug.ValueString()
	}
	channel.Description = model.Description.ValueString()
	channel.Lifecycle = model.Lifecycle.ValueString()
	channel.IsDefault = model.IsDefault.ValueBool()
	channel.TenantTags = tenantTags
	return diags
}

func setPlatformHubProjectTemplateChannel(model *schemas.PlatformHubProjectTemplateChannelModel, channel *platformhubprojecttemplates.Channel) {
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), channel.GitRef) {
		model.GitRef = types.StringValue(channel.GitRef)
	}
	model.Slug = types.StringValue(channel.Slug)
	model.ID = types.StringValue(platformHubGitID(model.GitRef.ValueString(), model.TemplateSlug.ValueString(), channel.Slug))
	model.Name = types.StringValue(channel.Name)
	model.Description = types.StringValue(channel.Description)
	model.Lifecycle = types.StringValue(channel.Lifecycle)
	model.IsDefault = types.BoolValue(channel.IsDefault)
	model.TenantTags = util.BuildStringSetOrEmpty(channel.TenantTags)
}

// importPlatformHubProjectTemplateChild imports a channel or lifecycle identified by <git_ref>:<template_slug>:<slug>.
func importPlatformHubProjectTemplateChild(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, what string) {
	parts, ok := splitPlatformHubImportID(req.ID, 3)
	if !ok {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import %s with <git_ref>:<template_slug>:<slug>, such as main:my-template:default. Got %q.", what, req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("template_slug"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[2])...)
}
