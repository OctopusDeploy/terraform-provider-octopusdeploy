package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ProjectTemplateParameterValuesResourceName = "project_template_parameter_values"

type ProjectTemplateParameterValuesSchema struct{}

var _ EntitySchema = ProjectTemplateParameterValuesSchema{}

type ProjectTemplateParameterValuesModel struct {
	SpaceID         types.String `tfsdk:"space_id"`
	ProjectID       types.String `tfsdk:"project_id"`
	Values          types.Map    `tfsdk:"values"`
	SensitiveValues types.Map    `tfsdk:"sensitive_values"`
	PackageValues   types.Map    `tfsdk:"package_values"`

	ResourceModel
}

type ProjectTemplatePackageValueModel struct {
	PackageID types.String `tfsdk:"package_id"`
	Feed      types.String `tfsdk:"feed"`
	Version   types.String `tfsdk:"version"`
}

func ProjectTemplatePackageValueAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"package_id": types.StringType,
		"feed":       types.StringType,
		"version":    types.StringType,
	}
}

func (p ProjectTemplateParameterValuesSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Sets the values a project created from a Platform Hub project template (the `project_template` attribute of `octopusdeploy_project`) " +
			"gives the template's parameters. Octopus replaces all of a project's values on every change, so one resource owns all of them. " +
			"Destroying it removes the values, except that Octopus keeps the values of parameters without a default until the project is deleted. Projects that keep their settings in Git are not supported yet.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this resource, the project ID.").
				Build(),
			"space_id": GetSpaceIdResourceSchema("project template parameter values"),
			"project_id": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Description("The ID of the project created from the template.").
				Build(),
			"values": util.ResourceMap(types.StringType).
				Optional().
				Computed().
				DefaultEmpty().
				Description("Values of parameters that are neither sensitive nor packages, keyed by parameter name. A parameter that takes several values, " +
					"such as environments, takes them as one comma-separated string of IDs.").
				Build(),
			"sensitive_values": util.ResourceMap(types.StringType).
				Optional().
				Computed().
				Sensitive().
				DefaultEmpty().
				Description("Values of `Sensitive` parameters, keyed by parameter name. Octopus never returns them, so Terraform cannot detect changes made to them outside Terraform.").
				Build(),
			"package_values": resourceSchema.MapNestedAttribute{
				Description: "Values of `Package` parameters, keyed by parameter name.",
				Optional:    true,
				Computed:    true,
				Default:     mapdefault.StaticValue(types.MapValueMust(types.ObjectType{AttrTypes: ProjectTemplatePackageValueAttributeTypes()}, map[string]attr.Value{})),
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: map[string]resourceSchema.Attribute{
						"package_id": util.ResourceString().
							Required().
							Validators(stringvalidator.LengthAtLeast(1)).
							Description("The ID of the package.").
							Build(),
						"feed": util.ResourceString().
							Required().
							Validators(stringvalidator.LengthAtLeast(1)).
							Description("The ID of the feed.").
							Build(),
						"version": util.ResourceString().
							Optional().
							Computed().
							Default("").
							Description("The version of the package. Empty lets releases choose it.").
							Build(),
					},
				},
			},
		},
	}
}

func (p ProjectTemplateParameterValuesSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
