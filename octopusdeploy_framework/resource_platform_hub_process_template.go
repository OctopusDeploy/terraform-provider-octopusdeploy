package octopusdeploy_framework

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProcessTemplateResource{}

type platformHubProcessTemplateResource struct {
	*Config
}

func NewPlatformHubProcessTemplateResource() resource.Resource {
	return &platformHubProcessTemplateResource{}
}

func (r *platformHubProcessTemplateResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProcessTemplateResourceName)
}

func (r *platformHubProcessTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProcessTemplateSchema{}.GetResourceSchema()
}

func (r *platformHubProcessTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProcessTemplateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import a Platform Hub process template with <git_ref>:<slug>, such as main:my-template. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
}

func (r *platformHubProcessTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProcessTemplateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := plan.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	created, err := platformhubprocesstemplates.Add(r.Client, platformhubprocesstemplates.ProcessTemplateDraft{
		GitRef:      gitRef,
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
	}, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub process template", platformHubGitWriteError(gitRef, err))
		return
	}

	plan.Slug = types.StringValue(created.Slug)
	plan.ID = types.StringValue(platformHubGitID(gitRef, created.Slug))

	// The server creates templates without steps, parameters or an icon, so they are a second commit.
	result := created
	if plan.Icon != nil || len(plan.Steps) > 0 || len(plan.Parameters) > 0 {
		processTemplate, diags := platformHubProcessTemplateFromModel(ctx, plan)
		resp.Diagnostics.Append(diags...)
		if !resp.Diagnostics.HasError() {
			result, err = platformhubprocesstemplates.Update(r.Client, processTemplate, plan.ChangeDescription.ValueString())
			if err != nil {
				resp.Diagnostics.AddError("Error adding steps and parameters to the Platform Hub process template",
					fmt.Sprintf("The template %q was created without them. Apply again to replace it.\n\n%s", created.Slug, platformHubGitWriteError(gitRef, err)))
			}
		}
		if resp.Diagnostics.HasError() {
			// Keep the created template in state, so it is replaced rather than left behind.
			state := plan
			resp.Diagnostics.Append(setPlatformHubProcessTemplate(&state, created, plan)...)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resp.Diagnostics.Append(setPlatformHubProcessTemplate(&plan, result, plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProcessTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProcessTemplateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	processTemplate, err := platformhubprocesstemplates.GetBySlug(r.Client, state.GitRef.ValueString(), state.Slug.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "Platform Hub process template"); err != nil {
			resp.Diagnostics.AddError("Error reading Platform Hub process template", err.Error())
		}
		return
	}

	prior := state
	state.ID = types.StringValue(platformHubGitID(state.GitRef.ValueString(), state.Slug.ValueString()))
	// Imported templates and state from before delete_all_versions have no value.
	if state.DeleteAllVersions.IsNull() {
		state.DeleteAllVersions = types.BoolValue(false)
	}
	resp.Diagnostics.Append(setPlatformHubProcessTemplate(&state, processTemplate, prior)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProcessTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProcessTemplateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Slug = state.Slug
	plan.ID = types.StringValue(platformHubGitID(plan.GitRef.ValueString(), state.Slug.ValueString()))

	// A change to change_description or delete_all_versions alone has nothing to commit.
	unchanged := plan
	unchanged.ChangeDescription = state.ChangeDescription
	// Another branch replaces the resource, so git_ref can only differ here in how the same branch is written.
	unchanged.GitRef = state.GitRef
	unchanged.DeleteAllVersions = state.DeleteAllVersions
	if reflect.DeepEqual(unchanged, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	processTemplate, diags := platformHubProcessTemplateFromModel(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	updated, err := platformhubprocesstemplates.Update(r.Client, processTemplate, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub process template", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	resp.Diagnostics.Append(setPlatformHubProcessTemplate(&plan, updated, plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProcessTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProcessTemplateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	slug := state.Slug.ValueString()

	// Octopus decides what a delete removes (see the resource description), so its refusals are reported as they are.
	// A template that is already gone is not an error.
	defer lockPlatformHubBranch(gitRef)()
	err := platformhubprocesstemplates.Delete(r.Client, gitRef, slug, platformhubprocesstemplates.DeleteOptions{
		ChangeDescription: state.ChangeDescription.ValueString(),
		DeleteAllVersions: state.DeleteAllVersions.ValueBool(),
	})
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Platform Hub process template", platformHubGitWriteError(gitRef, err))
		return
	}

	// Without the retiring-templates-and-policies feature toggle Octopus only deletes the file. With it, versions
	// published from other branches, tags and commits stay unless delete_all_versions is set.
	sharing, err := platformhubprocesstemplates.GetSharingConfiguration(r.Client, slug)
	if err == nil && (sharing.SharedToAllSpaces || len(sharing.IndividuallySharedSpaceIDs) > 0) {
		resp.Diagnostics.AddWarning("Platform Hub process template is still shared",
			fmt.Sprintf("Process template %q was deleted from branch %q but is still shared, so spaces can still use its published versions. "+
				"Octopus only removes the file when the retiring-templates-and-policies feature toggle is off. "+
				"Unshare it with octopusdeploy_platform_hub_process_template_share or in the Platform Hub UI.", slug, gitRef))
	}
	versions, err := platformhubprocesstemplates.ListVersions(r.Client, platformhubprocesstemplates.VersionsQuery{Slug: slug, Take: 1})
	if err == nil && len(versions) > 0 {
		resp.Diagnostics.AddWarning("Published versions of the Platform Hub process template remain",
			fmt.Sprintf("Process template %q was deleted from branch %q, but published versions of it remain in Octopus. "+
				"With the retiring-templates-and-policies feature toggle on, Octopus deletes the versions published from the branch, "+
				"and with delete_all_versions on the default branch every version; without the toggle it deletes none.", slug, gitRef))
	}
}

// platformHubProcessTemplateFromModel builds the template to send to the server. The slug must be known.
func platformHubProcessTemplateFromModel(ctx context.Context, model schemas.PlatformHubProcessTemplateModel) (*platformhubprocesstemplates.ProcessTemplate, diag.Diagnostics) {
	var diags diag.Diagnostics
	processTemplate := &platformhubprocesstemplates.ProcessTemplate{
		GitRef:      model.GitRef.ValueString(),
		Slug:        model.Slug.ValueString(),
		Name:        model.Name.ValueString(),
		Description: model.Description.ValueString(),
	}
	if model.Icon != nil {
		processTemplate.Icon = &platformhubprocesstemplates.Icon{ID: model.Icon.ID.ValueString(), Color: model.Icon.Color.ValueString()}
	}

	steps, stepDiags := platformHubProcessTemplateStepsFromModel(ctx, model.Steps)
	diags.Append(stepDiags...)
	parameters, parameterDiags := platformHubProcessTemplateParametersFromModel(ctx, model.Parameters)
	diags.Append(parameterDiags...)

	processTemplate.Steps = steps
	processTemplate.Parameters = parameters
	return processTemplate, diags
}

// setPlatformHubProcessTemplate sets the model from the server's template. prior supplies what the server does not
// return: sensitive parameter values and the casing of execution properties.
func setPlatformHubProcessTemplate(model *schemas.PlatformHubProcessTemplateModel, processTemplate *platformhubprocesstemplates.ProcessTemplate, prior schemas.PlatformHubProcessTemplateModel) diag.Diagnostics {
	var diags diag.Diagnostics

	// Keep the configured spelling of the Git reference (main or refs/heads/main).
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), processTemplate.GitRef) {
		model.GitRef = types.StringValue(processTemplate.GitRef)
	}
	model.Slug = types.StringValue(processTemplate.Slug)
	model.Name = types.StringValue(processTemplate.Name)
	model.Description = types.StringValue(processTemplate.Description)
	model.Icon = nil
	if processTemplate.Icon != nil {
		model.Icon = &schemas.PlatformHubProcessTemplateIconModel{
			ID:    types.StringValue(processTemplate.Icon.ID),
			Color: types.StringValue(processTemplate.Icon.Color),
		}
	}

	steps, stepDiags := platformHubProcessTemplateStepsToModel(processTemplate.Steps, prior.Steps)
	diags.Append(stepDiags...)
	model.Steps = steps

	parameters, parameterDiags := platformHubProcessTemplateParametersToModel(processTemplate.Parameters, prior.Parameters)
	diags.Append(parameterDiags...)
	model.Parameters = parameters

	return diags
}
