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

const PlatformHubProjectTemplateVersionResourceName = "platform_hub_project_template_version"

type PlatformHubProjectTemplateVersionSchema struct{}

var _ EntitySchema = PlatformHubProjectTemplateVersionSchema{}

type PlatformHubProjectTemplateVersionModel struct {
	GitRef        types.String `tfsdk:"git_ref"`
	Slug          types.String `tfsdk:"slug"`
	Version       types.String `tfsdk:"version"`
	ReleaseNotes  types.String `tfsdk:"release_notes"`
	IsPreRelease  types.Bool   `tfsdk:"is_pre_release"`
	VersionID     types.String `tfsdk:"version_id"`
	GitCommit     types.String `tfsdk:"git_commit"`
	PublishedDate types.String `tfsdk:"published_date"`

	ResourceModel
}

func (p PlatformHubProjectTemplateVersionSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Publishes a version of a Platform Hub project template, which projects in the spaces the template is shared with can then use. " +
			"Publishing takes the template as it is at the head of `git_ref`, so make this resource depend on the " +
			"`octopusdeploy_platform_hub_project_template` resources that write it (the process, parameters and variables). Octopus will not publish a template without deployment steps, or with a step that runs on a worker without a `WorkerPool` parameter. A published version cannot be changed or deleted: " +
			"changing `git_ref`, `slug`, `version` or `release_notes` publishes a new version, and destroying this resource only removes it from Terraform state. Destroying the template on a server with the `retiring-templates-and-policies` feature toggle deletes the versions published from its branch.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this project template version, `<git_ref>:<slug>:<version>`.").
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
				Description("The slug of the project template to publish.").
				Build(),
			"version": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The version to publish, a semantic version such as `1.0.0`, or `1.1.0-beta.1` for a pre-release. Octopus completes a partial version (`1.2` is published as `1.2.0`). It must be newer than every version of the template published so far, from any branch.").
				Build(),
			"release_notes": util.ResourceString().
				Optional().
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The release notes of the version.").
				Build(),
			"is_pre_release": util.ResourceBool().
				Computed().
				PlanModifiers(boolplanmodifier.UseStateForUnknown()).
				Description("Whether the version is a pre-release, which it is when `version` has a pre-release label.").
				Build(),
			"version_id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The server's ID of the published version, such as `ProjectTemplateVersions-1`.").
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

func (p PlatformHubProjectTemplateVersionSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
