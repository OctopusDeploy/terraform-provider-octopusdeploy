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

const PlatformHubProjectTemplateResourceName = "platform_hub_project_template"

// Feature toggles that Platform Hub project template features need. They are off by default on servers that have them.
const (
	ProjectTemplateLifecyclesFeatureToggle                    = "project-template-lifecycles"
	ProjectTemplatesManagedLifecyclesAndChannelsFeatureToggle = "project-templates-managed-lifecycles-and-channels"
	FlexibleProjectTemplatesFeatureToggle                     = "flexible-project-templates"
	RetiringTemplatesAndPoliciesFeatureToggle                 = "retiring-templates-and-policies"
)

type PlatformHubProjectTemplateSchema struct{}

var _ EntitySchema = PlatformHubProjectTemplateSchema{}

type PlatformHubProjectTemplateModel struct {
	GitRef                      types.String                         `tfsdk:"git_ref"`
	Slug                        types.String                         `tfsdk:"slug"`
	Name                        types.String                         `tfsdk:"name"`
	Description                 types.String                         `tfsdk:"description"`
	Icon                        *PlatformHubProcessTemplateIconModel `tfsdk:"icon"`
	TenantedDeploymentMode      types.String                         `tfsdk:"tenanted_deployment_mode"`
	Persistence                 types.String                         `tfsdk:"persistence"`
	Lifecycle                   types.String                         `tfsdk:"lifecycle_slug"`
	ManageChannelsAndLifecycles types.Bool                           `tfsdk:"manage_channels_and_lifecycles"`
	ChangeDescription           types.String                         `tfsdk:"change_description"`

	ResourceModel
}

// platformHubGitRefAttribute is the git_ref of a resource that writes to the Platform Hub repository.
func platformHubGitRefAttribute(what string) resourceSchema.StringAttribute {
	return platformHubGitRefAttributeWithWarning(what, "")
}

// platformHubGitRefAttributeWithWarning is platformHubGitRefAttribute with a plan warning when the branch changes.
func platformHubGitRefAttributeWithWarning(what string, warning string) resourceSchema.StringAttribute {
	return util.ResourceString().
		Required().
		Validators(stringvalidator.LengthAtLeast(1)).
		PlanModifiers(platformHubGitRefRequiresReplace(warning)).
		Description("The branch of the Platform Hub repository to write " + what + " to and read it from, such as `main` or `refs/heads/main`. The branch must exist and must not be protected in the Platform Hub version control settings. Changing it to another branch replaces the resource: Terraform deletes it from the old branch and creates it on the new one. Writing the same branch another way, such as `main` and `refs/heads/main`, does not.").
		Build()
}

// platformHubProjectTemplateSlugAttribute is the template_slug of a resource that belongs to a project template.
func platformHubProjectTemplateSlugAttribute() resourceSchema.StringAttribute {
	return util.ResourceString().
		Required().
		Validators(stringvalidator.LengthAtLeast(1)).
		PlanModifiers(stringplanmodifier.RequiresReplace()).
		Description("The slug of the project template, usually `octopusdeploy_platform_hub_project_template.<name>.slug`.").
		Build()
}

func platformHubChangeDescriptionAttribute(what string) resourceSchema.StringAttribute {
	return util.ResourceString().
		Optional().
		Description("The commit message for the commits that change " + what + ". Octopus writes its own message when not set. Changing only this does not make a commit.").
		Build()
}

func platformHubIconAttribute(what string) resourceSchema.SingleNestedAttribute {
	return resourceSchema.SingleNestedAttribute{
		Description: "The icon shown for " + what + ".",
		Optional:    true,
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The Font Awesome icon ID, such as `rocket`.").
				Build(),
			"color": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The background colour of the icon as a hex string, such as `#3CA4F3`.").
				Build(),
		},
	}
}

func (p PlatformHubProjectTemplateSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages the settings of a project template in the Platform Hub Git repository. Octopus stores the template as files on a branch " +
			"of the repository set in the Platform Hub version control settings, and each create or update is a commit to that branch. " +
			"Terraform reads the template from the branch, so changes made in Git show as drift. " +
			"Manage a template either with Terraform or by editing it in Git, not both. " +
			"The template's deployment process, parameters, variables, sensitive variables, channels and lifecycles are separate resources " +
			"(`octopusdeploy_platform_hub_project_template_process`, `_parameters`, `_variables`, `_sensitive_variables`, `_channel` and `_lifecycle`), " +
			"since Octopus stores and changes each of them separately. Publish versions with `octopusdeploy_platform_hub_project_template_version`, " +
			"share them with spaces with `octopusdeploy_platform_hub_project_template_share`, and create projects from them with the `project_template` " +
			"attribute of `octopusdeploy_project`. " +
			"Destroying this resource never unshares the template. When the server has the `" + RetiringTemplatesAndPoliciesFeatureToggle + "` feature toggle on, " +
			"it calls Octopus's delete, which removes the template's files from the branch and the versions published from that branch; Octopus refuses while " +
			"the template is shared (destroy `octopusdeploy_platform_hub_project_template_share` first) or used by a project. " +
			"Otherwise Octopus cannot delete a project template, so it stays in Git and is only removed from Terraform state.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this project template, `<git_ref>:<slug>`.").
				Build(),
			"git_ref": platformHubGitRefAttributeWithWarning("the template", platformHubTemplateGitRefWarning),
			"slug": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The slug of this project template, also the name of its folder in Git. Octopus makes it from the name when the template is created and keeps it when the name changes.").
				Build(),
			"name": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The name of this project template.").
				Build(),
			"description": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The description of this project template.").
				Build(),
			"icon": platformHubIconAttribute("this project template"),
			"tenanted_deployment_mode": util.ResourceString().
				Optional().
				Computed().
				Default("Untenanted").
				Validators(stringvalidator.OneOf("Untenanted", "TenantedOrUntenanted", "Tenanted")).
				Description("Whether projects created from the template deploy to tenants: `Untenanted`, `TenantedOrUntenanted` or `Tenanted`.").
				Build(),
			"persistence": util.ResourceString().
				Optional().
				Computed().
				Default("Octopus").
				Validators(stringvalidator.OneOf("Octopus", "Git")).
				Description("Where projects created from the template keep their settings: `Octopus`, or `Git` for version-controlled projects.").
				Build(),
			"lifecycle_slug": util.ResourceString().
				Optional().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The slug of the template lifecycle that projects created from the template use by default. Octopus creates the template with " +
					"a lifecycle with slug `default`. Setting it needs the `" + ProjectTemplateLifecyclesFeatureToggle + "` feature toggle and a template that manages channels and lifecycles.").
				Build(),
			"manage_channels_and_lifecycles": util.ResourceBool().
				Optional().
				Computed().
				PlanModifiers(boolplanmodifier.UseStateForUnknown()).
				Description("Whether projects created from the template get their channels and lifecycles from it (`octopusdeploy_platform_hub_project_template_channel` and `_lifecycle`). " +
					"Setting it needs the `" + ProjectTemplateLifecyclesFeatureToggle + "` and `" + ProjectTemplatesManagedLifecyclesAndChannelsFeatureToggle + "` feature toggles; " +
					"when they are on, Octopus creates templates that manage them. Turning it off deletes the template's channels and lifecycles.").
				Build(),
			"change_description": platformHubChangeDescriptionAttribute("the template settings"),
		},
	}
}

func (p PlatformHubProjectTemplateSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
