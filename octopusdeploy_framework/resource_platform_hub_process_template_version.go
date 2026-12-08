package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	goversion "github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProcessTemplateVersionResource{}

type platformHubProcessTemplateVersionResource struct {
	*Config
}

func NewPlatformHubProcessTemplateVersionResource() resource.Resource {
	return &platformHubProcessTemplateVersionResource{}
}

func (r *platformHubProcessTemplateVersionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProcessTemplateVersionResourceName)
}

func (r *platformHubProcessTemplateVersionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProcessTemplateVersionSchema{}.GetResourceSchema()
}

func (r *platformHubProcessTemplateVersionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProcessTemplateVersionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import a Platform Hub process template version with <git_ref>:<slug>:<version>, such as main:my-template:1.0.0. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("version"), parts[2])...)
}

func (r *platformHubProcessTemplateVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProcessTemplateVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The server rejects a pre-release flag that does not match the version, so it follows from the version.
	isPreRelease := false
	if parsed, err := goversion.NewVersion(plan.Version.ValueString()); err == nil {
		isPreRelease = parsed.Prerelease() != ""
	}

	published, err := platformhubprocesstemplates.CreateVersion(r.Client, platformhubprocesstemplates.VersionDraft{
		GitRef:       plan.GitRef.ValueString(),
		Slug:         plan.Slug.ValueString(),
		Version:      plan.Version.ValueString(),
		IsPreRelease: isPreRelease,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error publishing Platform Hub process template version", err.Error())
		return
	}

	setPlatformHubProcessTemplateVersion(&plan, published)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProcessTemplateVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProcessTemplateVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	version, err := findPlatformHubProcessTemplateVersion(r.Client, state.Slug.ValueString(), state.Version.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Version %s of process template %q", state.Version.ValueString(), state.Slug.ValueString())) {
			resp.Diagnostics.AddError("Error reading Platform Hub process template version", err.Error())
		}
		return
	}
	if version == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	setPlatformHubProcessTemplateVersion(&state, version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProcessTemplateVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every other change replaces the version, so only git_ref written another way for the same branch gets here: there is nothing to publish.
	var plan schemas.PlatformHubProcessTemplateVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProcessTemplateVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProcessTemplateVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A version that is already gone, such as one Octopus deleted with its template, needs nothing.
	version, err := findPlatformHubProcessTemplateVersion(r.Client, state.Slug.ValueString(), state.Version.ValueString())
	if err == nil && version == nil {
		return
	}

	resp.Diagnostics.AddWarning(
		"Platform Hub process template version removed from Terraform state only",
		fmt.Sprintf("Octopus cannot delete a single published process template version, so version %s of process template %q stays in Octopus. "+
			"With the retiring-templates-and-policies feature toggle on, Octopus deletes it when the template is deleted from the branch it was published from.",
			state.Version.ValueString(), state.Slug.ValueString()),
	)
}

// findPlatformHubProcessTemplateVersion returns the published version of a template, or nil when there is none. The
// server completes partial versions (1.2 is published as 1.2.0), so versions are compared as semantic versions.
func findPlatformHubProcessTemplateVersion(client newclient.Client, slug string, version string) (*platformhubprocesstemplates.ProcessTemplateVersion, error) {
	const take = 100
	for skip := 0; ; skip += take {
		page, err := platformhubprocesstemplates.ListVersions(client, platformhubprocesstemplates.VersionsQuery{Slug: slug, Skip: skip, Take: take})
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

func platformHubVersionsEqual(a, b string) bool {
	if a == b {
		return true
	}
	versionA, errA := goversion.NewVersion(a)
	versionB, errB := goversion.NewVersion(b)
	return errA == nil && errB == nil && versionA.Equal(versionB) && versionA.Prerelease() == versionB.Prerelease()
}

func setPlatformHubProcessTemplateVersion(model *schemas.PlatformHubProcessTemplateVersionModel, version *platformhubprocesstemplates.ProcessTemplateVersion) {
	// Keep the configured spelling of the Git reference (main or refs/heads/main).
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), version.GitRef) {
		model.GitRef = types.StringValue(version.GitRef)
	}
	model.ID = types.StringValue(platformHubGitID(model.GitRef.ValueString(), model.Slug.ValueString(), model.Version.ValueString()))
	model.IsPreRelease = types.BoolValue(version.IsPreRelease)
	model.VersionID = types.StringValue(version.ID)
	model.GitCommit = types.StringValue(version.GitCommit)
	model.PublishedDate = types.StringValue(version.PublishedDate.Format(time.RFC3339))
}
