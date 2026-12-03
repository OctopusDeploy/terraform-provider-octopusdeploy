package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubProjectTemplateParametersResourceName = "platform_hub_project_template_parameters"

type PlatformHubProjectTemplateParametersSchema struct{}

var _ EntitySchema = PlatformHubProjectTemplateParametersSchema{}

type PlatformHubProjectTemplateParametersModel struct {
	GitRef            types.String                               `tfsdk:"git_ref"`
	TemplateSlug      types.String                               `tfsdk:"template_slug"`
	Parameters        []PlatformHubProjectTemplateParameterModel `tfsdk:"parameters"`
	ChangeDescription types.String                               `tfsdk:"change_description"`

	ResourceModel
}

type PlatformHubProjectTemplateParameterModel struct {
	Name            types.String                                    `tfsdk:"name"`
	Label           types.String                                    `tfsdk:"label"`
	HelpText        types.String                                    `tfsdk:"help_text"`
	DisplaySettings types.Map                                       `tfsdk:"display_settings"`
	DefaultValues   []PlatformHubProjectTemplateParameterValueModel `tfsdk:"default_values"`
}

type PlatformHubProjectTemplateParameterValueModel struct {
	Value types.String `tfsdk:"value"`
	Scope types.Map    `tfsdk:"scope"`
}

var platformHubProjectTemplateScopeType = types.MapType{ElemType: types.SetType{ElemType: types.StringType}}

func PlatformHubProjectTemplateParameterValueAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"value": types.StringType,
		"scope": platformHubProjectTemplateScopeType,
	}
}

func (p PlatformHubProjectTemplateParametersSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages the parameters of a Platform Hub project template, which projects created from the template give values " +
			"(see `octopusdeploy_project_template_parameter_values`). Octopus stores them in one file in the template's folder on a branch of the " +
			"Platform Hub repository and replaces them all on every change, so one resource owns all the parameters of a template. Each change is a " +
			"commit to that branch, and changes made in Git show as drift. Destroying this resource commits an empty parameter list.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this resource, `<git_ref>:<template_slug>`.").
				Build(),
			"git_ref":       platformHubGitRefAttribute("the parameters"),
			"template_slug": platformHubProjectTemplateSlugAttribute(),
			"parameters": resourceSchema.ListNestedAttribute{
				Description: "The parameters, in the order Octopus shows them. Steps and variables refer to a parameter by its name, as a variable (`#{Name}`), in `worker_pool_variable`, or in a scope.",
				Required:    true,
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: map[string]resourceSchema.Attribute{
						"name": util.ResourceString().
							Required().
							Validators(stringvalidator.LengthAtLeast(1)).
							Description("The name of the parameter, unique in the template.").
							Build(),
						"label": util.ResourceString().
							Optional().
							Computed().
							Default("").
							Description("The label shown for the parameter.").
							Build(),
						"help_text": util.ResourceString().
							Optional().
							Computed().
							Default("").
							Description("The help shown for the parameter.").
							Build(),
						"display_settings": util.ResourceMap(types.StringType).
							Required().
							Description("The display settings of the parameter. `Octopus.ControlType` sets its type, such as `SingleLineText`, `MultiLineText`, `Select`, `Checkbox`, `Sensitive`, `WorkerPool`, `Environments`, `TargetTags`, `TenantTags`, `Package` or `Project`. A `Select` parameter lists its options in `Octopus.SelectOptions`, one `value|label` per line.").
							Build(),
						"default_values": resourceSchema.ListNestedAttribute{
							Description: "The default values of the parameter, each with an optional scope.",
							Optional:    true,
							Computed:    true,
							Default:     listdefault.StaticValue(types.ListValueMust(types.ObjectType{AttrTypes: PlatformHubProjectTemplateParameterValueAttributeTypes()}, []attr.Value{})),
							NestedObject: resourceSchema.NestedAttributeObject{
								Attributes: map[string]resourceSchema.Attribute{
									"value": util.ResourceString().
										Required().
										Description("The value.").
										Build(),
									"scope": util.ResourceMap(types.SetType{ElemType: types.StringType}).
										Optional().
										Computed().
										DefaultEmpty().
										Description("The scope of the value, keyed by scope field.").
										Build(),
								},
							},
						},
					},
				},
			},
			"change_description": platformHubChangeDescriptionAttribute("the parameters"),
		},
	}
}

func (p PlatformHubProjectTemplateParametersSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
