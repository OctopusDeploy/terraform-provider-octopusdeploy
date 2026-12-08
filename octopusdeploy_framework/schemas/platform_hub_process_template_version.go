package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubProcessTemplateVersionResourceName = "platform_hub_process_template_version"

type PlatformHubProcessTemplateVersionSchema struct{}

var _ EntitySchema = PlatformHubProcessTemplateVersionSchema{}

type PlatformHubProcessTemplateVersionModel struct {
	GitRef        types.String `tfsdk:"git_ref"`
	Slug          types.String `tfsdk:"slug"`
	Version       types.String `tfsdk:"version"`
	IsPreRelease  types.Bool   `tfsdk:"is_pre_release"`
	VersionID     types.String `tfsdk:"version_id"`
	GitCommit     types.String `tfsdk:"git_commit"`
	PublishedDate types.String `tfsdk:"published_date"`

	ResourceModel
}

func (p PlatformHubProcessTemplateVersionSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Publishes a version of a Platform Hub process template, which projects in the spaces the template is shared with can then use. " +
			"Publishing takes the template as it is at the head of `git_ref`, so make this resource depend on the " +
			"`octopusdeploy_platform_hub_process_template` that writes it. A published version cannot be changed, and Octopus cannot delete a single version: " +
			"changing `git_ref`, `slug` or `version` publishes a new version, and destroying this resource only removes it from Terraform state, with a warning. " +
			"With the `retiring-templates-and-policies` feature toggle on, Octopus deletes the versions published from a branch when the template is deleted from that branch " +
			"(destroying the `octopusdeploy_platform_hub_process_template`), and every version with its `delete_all_versions` on the default branch.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this process template version, `<git_ref>:<slug>:<version>`.").
				Build(),
			"git_ref": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(platformHubGitRefRequiresReplace(platformHubVersionGitRefWarning)).
				Description("The branch or tag of the Platform Hub repository to publish the template from, such as `main` or `refs/heads/main`.").
				Build(),
			"slug": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The slug of the process template to publish.").
				Build(),
			"version": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The version to publish, a semantic version such as `1.0.0`, or `1.1.0-beta.1` for a pre-release. Octopus completes a partial version (`1.2` is published as `1.2.0`). It must be newer than every version of the template published so far, from any branch.").
				Build(),
			"is_pre_release": util.ResourceBool().
				Computed().
				PlanModifiers(boolplanmodifier.UseStateForUnknown()).
				Description("Whether the version is a pre-release, which it is when `version` has a pre-release label.").
				Build(),
			"version_id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The server's ID of the published version, such as `ProcessTemplateVersions-1`.").
				Build(),
			"git_commit": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The commit the version was published from.").
				Build(),
			"published_date": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("When the version was published, in RFC 3339 format.").
				Build(),
		},
	}
}

func (p PlatformHubProcessTemplateVersionSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
