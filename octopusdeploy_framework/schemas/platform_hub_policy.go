package schemas

import (
	"regexp"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubPolicyResourceName = "platform_hub_policy"

// PlatformHubPolicySlugPattern is what the server accepts as a policy slug. The slug is also the Rego package name.
var PlatformHubPolicySlugPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

type PlatformHubPolicySchema struct{}

var _ EntitySchema = PlatformHubPolicySchema{}

type PlatformHubPolicyModel struct {
	GitRef            types.String `tfsdk:"git_ref"`
	Slug              types.String `tfsdk:"slug"`
	Name              types.String `tfsdk:"name"`
	Description       types.String `tfsdk:"description"`
	ScopeRego         types.String `tfsdk:"scope_rego"`
	ConditionsRego    types.String `tfsdk:"conditions_rego"`
	ViolationAction   types.String `tfsdk:"violation_action"`
	ViolationReason   types.String `tfsdk:"violation_reason"`
	ChangeDescription types.String `tfsdk:"change_description"`

	ResourceModel
}

func (p PlatformHubPolicySchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages a policy in the Platform Hub Git repository. Octopus stores the policy as a file on a branch " +
			"of the repository set in the Platform Hub version control settings, and each create or update is a commit to that branch. " +
			"Terraform reads the policy from the branch, so changes made to the file in Git show as drift. " +
			"Manage a policy either with Terraform or by editing it in Git, not both. " +
			"Publish and activate versions of the policy with `octopusdeploy_platform_hub_policy_version`. " +
			"Destroying this resource deletes the policy the way Octopus does. With the `retiring-templates-and-policies` feature toggle on, " +
			"Octopus deletes the file from the branch, in a commit with `change_description` as its message, and the versions published from the branch, " +
			"and refuses while one of those versions is active: destroy or deactivate the `octopusdeploy_platform_hub_policy_version` first " +
			"(Terraform destroys it first when it refers to this resource). Versions published from other branches stay. " +
			"Without the toggle, Octopus has no API to delete a policy: destroying this resource removes it from Terraform state, with a warning, and leaves the file " +
			"(`<base path>/policies/<slug>.ocl`) on the branch, with any published versions. Delete the file in Git to remove the policy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this policy, `<git_ref>:<slug>`.").
				Build(),
			"git_ref": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(platformHubGitRefRequiresReplace(platformHubPolicyGitRefWarning)).
				Description("The branch of the Platform Hub repository to write the policy to and read it from, such as `main` or `refs/heads/main`. The branch must exist and must not be protected in the Platform Hub version control settings. Changing it to another branch replaces the resource: Terraform deletes it from the old branch and creates it on the new one. Writing the same branch another way, such as `main` and `refs/heads/main`, does not.").
				Build(),
			"slug": util.ResourceString().
				Required().
				Validators(stringvalidator.RegexMatches(PlatformHubPolicySlugPattern, "must start with a letter and contain only letters, digits and underscores")).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The unique slug of this policy, also its file name. It must start with a letter and contain only letters, digits and underscores, and the Rego in `scope_rego` and `conditions_rego` must use it as the package name.").
				Build(),
			"name": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The name of this policy.").
				Build(),
			"description": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The description of this policy.").
				Build(),
			"scope_rego": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The Rego that decides which deployments and runbook runs the policy applies to.").
				Build(),
			"conditions_rego": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The Rego that decides whether a deployment or runbook run in scope complies with the policy.").
				Build(),
			"violation_action": util.ResourceString().
				Optional().
				Computed().
				Default("block").
				Validators(stringvalidator.OneOf("block", "warn")).
				Description("What happens when a deployment or runbook run does not comply: `block` (the default) or `warn`.").
				Build(),
			"violation_reason": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The message shown when a deployment or runbook run does not comply.").
				Build(),
			"change_description": util.ResourceString().
				Optional().
				Description("The commit message for the commits Terraform makes. Octopus writes its own message when not set. Changing only this does not make a commit.").
				Build(),
		},
	}
}

func (p PlatformHubPolicySchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
