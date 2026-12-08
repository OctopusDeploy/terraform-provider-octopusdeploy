package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateVersionResource{}

type platformHubProjectTemplateVersionResource struct {
	*Config
}

func NewPlatformHubProjectTemplateVersionResource() resource.Resource {
	return &platformHubProjectTemplateVersionResource{}
}

func (r *platformHubProjectTemplateVersionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateVersionResourceName)
}

func (r *platformHubProjectTemplateVersionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateVersionSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateVersionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProjectTemplateVersionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import a Platform Hub project template version with <git_ref>:<slug>:<version>, such as main:my-template:1.0.0. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("version"), parts[2])...)
}

func (r *platformHubProjectTemplateVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	published, err := platformhubprojecttemplates.CreateVersion(r.Client, platformhubprojecttemplates.VersionDraft{
		GitRef:       plan.GitRef.ValueString(),
		Slug:         plan.Slug.ValueString(),
		Version:      plan.Version.ValueString(),
		ReleaseNotes: plan.ReleaseNotes.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error publishing Platform Hub project template version", err.Error())
		return
	}

	setPlatformHubProjectTemplateVersion(&plan, published)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	version, err := findPlatformHubProjectTemplateVersion(r.Client, state.Slug.ValueString(), state.Version.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Version %s of project template %q", state.Version.ValueString(), state.Slug.ValueString())) {
			resp.Diagnostics.AddError("Error reading Platform Hub project template version", err.Error())
		}
		return
	}
	if version == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	setPlatformHubProjectTemplateVersion(&state, version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every other change replaces the version, so only git_ref written another way for the same branch gets here: there is nothing to publish.
	var plan schemas.PlatformHubProjectTemplateVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddWarning(
		"Platform Hub project template version removed from Terraform state only",
		fmt.Sprintf("Octopus cannot delete a published project template version, so version %s of project template %q stays in Octopus.",
			state.Version.ValueString(), state.Slug.ValueString()),
	)
}

// findPlatformHubProjectTemplateVersion returns the published version of a template, or nil when there is none. The
// server completes partial versions (1.2 is published as 1.2.0), so versions are compared as semantic versions.
func findPlatformHubProjectTemplateVersion(client newclient.Client, slug string, version string) (*platformhubprojecttemplates.ProjectTemplateVersion, error) {
	const take = 100
	for skip := 0; ; skip += take {
		page, err := platformhubprojecttemplates.ListVersions(client, platformhubprojecttemplates.VersionsQuery{Slug: slug, Skip: skip, Take: take})
		if err != nil {
			return nil, err
		}
		for _, item := range page {
			if item != nil && platformHubVersionsEqual(item.Version, version) {
				return item, nil
			}
		}
		if len(page) < take {
			return nil, nil
		}
	}
}

func setPlatformHubProjectTemplateVersion(model *schemas.PlatformHubProjectTemplateVersionModel, version *platformhubprojecttemplates.ProjectTemplateVersion) {
	// Keep the configured spelling of the Git reference (main or refs/heads/main).
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), version.GitRef) {
		model.GitRef = types.StringValue(version.GitRef)
	}
	model.ID = types.StringValue(platformHubGitID(model.GitRef.ValueString(), model.Slug.ValueString(), model.Version.ValueString()))
	model.IsPreRelease = types.BoolValue(version.IsPreRelease)
	model.VersionID = types.StringValue(version.ID)
	model.GitCommit = types.StringValue(version.GitCommit)
	model.PublishedDate = types.StringValue(version.PublishedDate.Format(time.RFC3339))
	// Keep a configured empty value rather than reading back an omitted one.
	if version.ReleaseNotes != "" || model.ReleaseNotes.IsUnknown() {
		model.ReleaseNotes = util.StringOrNull(version.ReleaseNotes)
	}
}
