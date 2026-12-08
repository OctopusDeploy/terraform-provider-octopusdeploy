package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubProcessTemplateShareResourceName = "platform_hub_process_template_share"

type PlatformHubProcessTemplateShareSchema struct{}

var _ EntitySchema = PlatformHubProcessTemplateShareSchema{}

type PlatformHubProcessTemplateShareModel struct {
	GitRef             types.String `tfsdk:"git_ref"`
	Slug               types.String `tfsdk:"slug"`
	SpaceIDs           types.Set    `tfsdk:"space_ids"`
	ShareWithAllSpaces types.Bool   `tfsdk:"share_with_all_spaces"`

	ResourceModel
}

func (p PlatformHubProcessTemplateShareSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Shares a Platform Hub process template with spaces, so projects in those spaces can use its published versions. " +
			"Octopus keeps one sharing setting per template slug, whichever branch the template is on, so use one of these resources per template. " +
			"Destroying it unshares the template, on every branch. Destroy this resource before deleting the template (Terraform does this when the resource " +
			"refers to the template's `slug`): with the `retiring-templates-and-policies` feature toggle on, Octopus refuses to delete a shared template, and without it " +
			"Octopus cannot unshare a template whose file has been deleted from `git_ref`.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this resource, the template slug. Sharing applies to the template on every branch, so the ID has no branch. Import it with `<git_ref>:<slug>`, because `git_ref` is required.").
				Build(),
			"git_ref": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("A branch or tag of the Platform Hub repository that has the template. Octopus only checks that the template exists there; sharing applies to every version of the template.").
				Build(),
			"slug": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The slug of the process template to share.").
				Build(),
			"space_ids": util.ResourceSet(types.StringType).
				Optional().
				Computed().
				DefaultEmpty().
				Description("The IDs of the spaces to share the template with. Leave it empty when `share_with_all_spaces` is set.").
				Build(),
			"share_with_all_spaces": util.ResourceBool().
				Optional().
				Computed().
				Default(false).
				Description("Whether to share the template with every space, including spaces created later.").
				Build(),
		},
	}
}

func (p PlatformHubProcessTemplateShareSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
