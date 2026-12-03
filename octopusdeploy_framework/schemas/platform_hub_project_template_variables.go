package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	PlatformHubProjectTemplateVariablesResourceName          = "platform_hub_project_template_variables"
	PlatformHubProjectTemplateSensitiveVariablesResourceName = "platform_hub_project_template_sensitive_variables"
)

type PlatformHubProjectTemplateVariablesSchema struct{}
type PlatformHubProjectTemplateSensitiveVariablesSchema struct{}

var _ EntitySchema = PlatformHubProjectTemplateVariablesSchema{}
var _ EntitySchema = PlatformHubProjectTemplateSensitiveVariablesSchema{}

type PlatformHubProjectTemplateVariablesModel struct {
	GitRef            types.String                              `tfsdk:"git_ref"`
	TemplateSlug      types.String                              `tfsdk:"template_slug"`
	Variables         []PlatformHubProjectTemplateVariableModel `tfsdk:"variables"`
	ChangeDescription types.String                              `tfsdk:"change_description"`

	ResourceModel
}

type PlatformHubProjectTemplateVariableModel struct {
	Name        types.String `tfsdk:"name"`
	Value       types.String `tfsdk:"value"`
	Description types.String `tfsdk:"description"`
	Type        types.String `tfsdk:"type"`
	Scope       types.Map    `tfsdk:"scope"`
}

type PlatformHubProjectTemplateSensitiveVariablesModel struct {
	TemplateSlug types.String                                       `tfsdk:"template_slug"`
	Variables    []PlatformHubProjectTemplateSensitiveVariableModel `tfsdk:"variables"`

	ResourceModel
}

type PlatformHubProjectTemplateSensitiveVariableModel struct {
	Name        types.String `tfsdk:"name"`
	Value       types.String `tfsdk:"value"`
	Description types.String `tfsdk:"description"`
	Scope       types.Map    `tfsdk:"scope"`
}

const platformHubProjectTemplateScopeDescription = "The scope of the variable, keyed by scope field. `EnvironmentParameter`, `TargetTagParameter` and `TenantTagParameter` list names of template parameters " +
	"with those control types, and `ProcessTemplateStep` lists slugs of process template usages."

func platformHubProjectTemplateVariableAttributes(sensitive bool) map[string]resourceSchema.Attribute {
	value := util.ResourceString().Required().Description("The value of the variable.")
	if sensitive {
		value = util.ResourceString().Required().Sensitive().
			Description("The value of the variable. Octopus never returns it, so Terraform cannot detect changes made to it outside Terraform.")
	}
	attributes := map[string]resourceSchema.Attribute{
		"name": util.ResourceString().
			Required().
			Validators(stringvalidator.LengthAtLeast(1)).
			Description("The name of the variable.").
			Build(),
		"value": value.Build(),
		"description": util.ResourceString().
			Optional().
			Computed().
			Default("").
			Description("The description of the variable.").
			Build(),
		"scope": util.ResourceMap(types.SetType{ElemType: types.StringType}).
			Optional().
			Computed().
			DefaultEmpty().
			Description(platformHubProjectTemplateScopeDescription).
			Build(),
	}
	if !sensitive {
		attributes["type"] = util.ResourceString().
			Optional().
			Computed().
			Default("String").
			Validators(stringvalidator.NoneOf("Sensitive")).
			Description("The type of the variable, such as `String`. Sensitive variables belong in `octopusdeploy_platform_hub_project_template_sensitive_variables`.").
			Build()
	}
	return attributes
}

func (p PlatformHubProjectTemplateVariablesSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages the variables of a Platform Hub project template that are not sensitive. Octopus stores them in one file in the template's folder " +
			"on a branch of the Platform Hub repository and replaces them all on every change, so one resource owns all of them. Each change is a commit to that branch, " +
			"and changes made in Git show as drift. Octopus keeps sensitive variables out of Git: manage them with " +
			"`octopusdeploy_platform_hub_project_template_sensitive_variables`. Destroying this resource commits an empty variable list.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this resource, `<git_ref>:<template_slug>`.").
				Build(),
			"git_ref":       platformHubGitRefAttribute("the variables"),
			"template_slug": platformHubProjectTemplateSlugAttribute(),
			"variables": resourceSchema.ListNestedAttribute{
				Description: "The variables. A name can appear more than once with different scopes.",
				Required:    true,
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: platformHubProjectTemplateVariableAttributes(false),
				},
			},
			"change_description": platformHubChangeDescriptionAttribute("the variables"),
		},
	}
}

func (p PlatformHubProjectTemplateVariablesSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

func (p PlatformHubProjectTemplateSensitiveVariablesSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages the sensitive variables of a Platform Hub project template. Octopus keeps them in its database, not in Git, so they apply " +
			"to the template on every branch, and replaces them all on every change, so one resource owns all of them. Octopus never returns the values: " +
			"Terraform keeps them in state and sends every value on every change. Destroying this resource removes them.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this resource, the template slug.").
				Build(),
			"template_slug": platformHubProjectTemplateSlugAttribute(),
			"variables": resourceSchema.ListNestedAttribute{
				Description: "The sensitive variables. A name can appear more than once with different scopes.",
				Required:    true,
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: platformHubProjectTemplateVariableAttributes(true),
				},
			},
		},
	}
}

func (p PlatformHubProjectTemplateSensitiveVariablesSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
