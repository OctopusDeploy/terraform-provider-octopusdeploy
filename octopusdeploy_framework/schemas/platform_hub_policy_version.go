package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubPolicyVersionResourceName = "platform_hub_policy_version"

type PlatformHubPolicyVersionSchema struct{}

var _ EntitySchema = PlatformHubPolicyVersionSchema{}

type PlatformHubPolicyVersionModel struct {
	GitRef        types.String `tfsdk:"git_ref"`
	Slug          types.String `tfsdk:"slug"`
	Version       types.String `tfsdk:"version"`
	IsActive      types.Bool   `tfsdk:"is_active"`
	GitCommit     types.String `tfsdk:"git_commit"`
	PublishedDate types.String `tfsdk:"published_date"`

	ResourceModel
}

func (p PlatformHubPolicyVersionSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Publishes a version of a Platform Hub policy and activates or deactivates it. " +
			"Publishing takes the policy as it is at the head of `git_ref`, so make this resource depend on the " +
			"`octopusdeploy_platform_hub_policy` that writes it. A published version cannot be changed, and Octopus cannot delete a single version: " +
			"changing `git_ref`, `slug` or `version` publishes a new version, and destroying this resource deactivates " +
			"the version and removes it from Terraform state, leaving it in Octopus. With the `retiring-templates-and-policies` feature toggle on, " +
			"Octopus deletes the versions published from a branch when the policy is deleted from that branch (destroying the " +
			"`octopusdeploy_platform_hub_policy`), and refuses while one of them is active, which is why destroying this resource deactivates it. Only one version of a policy is " +
			"active at a time, so set `is_active` on one version per policy; use `create_before_destroy` to activate a " +
			"new version before the old one is deactivated.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this policy version, `<git_ref>:<slug>:<version>`.").
				Build(),
			"git_ref": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(platformHubGitRefRequiresReplace(platformHubVersionGitRefWarning)).
				Description("The branch or tag of the Platform Hub repository to publish the policy from, such as `main` or `refs/heads/main`.").
				Build(),
			"slug": util.ResourceString().
				Required().
				Validators(stringvalidator.RegexMatches(PlatformHubPolicySlugPattern, "must start with a letter and contain only letters, digits and underscores")).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The slug of the policy to publish.").
				Build(),
			"version": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The version to publish, a semantic version such as `1.0.0` or `1.1.0-beta.1`. It must be newer than every version of the policy published so far, from any branch.").
				Build(),
			"is_active": util.ResourceBool().
				Optional().
				Computed().
				Default(false).
				Description("Whether this version is the active version of the policy, the one Octopus evaluates. Changing it activates or deactivates the version in place. Activating a version deactivates the policy's other versions.").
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

func (p PlatformHubPolicyVersionSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
