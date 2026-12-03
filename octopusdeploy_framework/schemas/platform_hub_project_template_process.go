package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubProjectTemplateProcessResourceName = "platform_hub_project_template_process"

type PlatformHubProjectTemplateProcessSchema struct{}

var _ EntitySchema = PlatformHubProjectTemplateProcessSchema{}

type PlatformHubProjectTemplateProcessModel struct {
	GitRef            types.String                                    `tfsdk:"git_ref"`
	TemplateSlug      types.String                                    `tfsdk:"template_slug"`
	Elements          []PlatformHubProjectTemplateProcessElementModel `tfsdk:"elements"`
	ChangeDescription types.String                                    `tfsdk:"change_description"`

	ResourceModel
}

// PlatformHubProjectTemplateProcessElementModel is a step or a slot; exactly one is set.
type PlatformHubProjectTemplateProcessElementModel struct {
	Step *PlatformHubProcessTemplateStepModel `tfsdk:"step"`
	Slot *PlatformHubProjectTemplateSlotModel `tfsdk:"slot"`
}

type PlatformHubProjectTemplateSlotModel struct {
	Name        types.String `tfsdk:"name"`
	Slug        types.String `tfsdk:"slug"`
	Description types.String `tfsdk:"description"`
}

func (p PlatformHubProjectTemplateProcessSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages the deployment process of a Platform Hub project template. Octopus stores it in the template's folder on a branch of the " +
			"Platform Hub repository, and each change is a commit to that branch. Terraform reads it from the branch, so changes made in Git show as drift. " +
			"Terraform owns the whole process: applying writes the configured steps and slots and removes anything else, including process template usages " +
			"and the step settings this resource does not support yet. Destroying this resource commits an empty process. " +
			"Steps use the attributes of the steps of `octopusdeploy_platform_hub_process_template`. A step that runs on a worker refers to a template parameter " +
			"with control type `WorkerPool` in `worker_pool_variable`, and Octopus will not publish a version until every step does, " +
			"so make this resource depend on `octopusdeploy_platform_hub_project_template_parameters`.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this resource, `<git_ref>:<template_slug>`.").
				Build(),
			"git_ref":       platformHubGitRefAttribute("the deployment process"),
			"template_slug": platformHubProjectTemplateSlugAttribute(),
			"elements": resourceSchema.ListNestedAttribute{
				Description: "The steps and slots of the process, in the order they run. Each element sets either `step` or `slot`.",
				Required:    true,
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: map[string]resourceSchema.Attribute{
						"step": resourceSchema.SingleNestedAttribute{
							Description: "A deployment step, with the attributes of the steps of `octopusdeploy_platform_hub_process_template`.",
							Optional:    true,
							Attributes:  platformHubProcessTemplateStepAttributes(),
							Validators: []validator.Object{
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("step"), path.MatchRelative().AtParent().AtName("slot")),
							},
						},
						"slot": resourceSchema.SingleNestedAttribute{
							Description: "A placeholder that projects created from the template fill with their own steps. Slots need the `" + FlexibleProjectTemplatesFeatureToggle + "` feature toggle.",
							Optional:    true,
							Attributes: map[string]resourceSchema.Attribute{
								"name": util.ResourceString().
									Required().
									Validators(stringvalidator.LengthAtLeast(1)).
									Description("The name of the slot.").
									Build(),
								"slug": util.ResourceString().
									Optional().
									Computed().
									Description("The slug of the slot, unique in the process. Octopus makes it from the name when not set.").
									Build(),
								"description": util.ResourceString().
									Optional().
									Computed().
									Default("").
									Description("The description of the slot.").
									Build(),
							},
						},
					},
				},
			},
			"change_description": platformHubChangeDescriptionAttribute("the deployment process"),
		},
	}
}

func PlatformHubProjectTemplateSlotAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":        types.StringType,
		"slug":        types.StringType,
		"description": types.StringType,
	}
}

func (p PlatformHubProjectTemplateProcessSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
