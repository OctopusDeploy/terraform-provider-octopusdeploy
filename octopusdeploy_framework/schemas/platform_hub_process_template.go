package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubProcessTemplateResourceName = "platform_hub_process_template"

type PlatformHubProcessTemplateSchema struct{}

var _ EntitySchema = PlatformHubProcessTemplateSchema{}

type PlatformHubProcessTemplateModel struct {
	GitRef            types.String                               `tfsdk:"git_ref"`
	Slug              types.String                               `tfsdk:"slug"`
	Name              types.String                               `tfsdk:"name"`
	Description       types.String                               `tfsdk:"description"`
	Icon              *PlatformHubProcessTemplateIconModel       `tfsdk:"icon"`
	Parameters        []PlatformHubProcessTemplateParameterModel `tfsdk:"parameters"`
	Steps             []PlatformHubProcessTemplateStepModel      `tfsdk:"steps"`
	ChangeDescription types.String                               `tfsdk:"change_description"`
	DeleteAllVersions types.Bool                                 `tfsdk:"delete_all_versions"`

	ResourceModel
}

type PlatformHubProcessTemplateIconModel struct {
	ID    types.String `tfsdk:"id"`
	Color types.String `tfsdk:"color"`
}

type PlatformHubProcessTemplateParameterModel struct {
	Name            types.String                                    `tfsdk:"name"`
	Label           types.String                                    `tfsdk:"label"`
	HelpText        types.String                                    `tfsdk:"help_text"`
	IsOptional      types.Bool                                      `tfsdk:"is_optional"`
	DisplaySettings types.Map                                       `tfsdk:"display_settings"`
	DefaultValues   []PlatformHubProcessTemplateParameterValueModel `tfsdk:"default_values"`
}

type PlatformHubProcessTemplateParameterValueModel struct {
	Value          types.String `tfsdk:"value"`
	SensitiveValue types.String `tfsdk:"sensitive_value"`
	Scope          types.Map    `tfsdk:"scope"`
}

// PlatformHubProcessTemplateStepModel holds the attributes of octopusdeploy_process_step that process templates support.
type PlatformHubProcessTemplateStepModel struct {
	Name                types.String                            `tfsdk:"name"`
	Type                types.String                            `tfsdk:"type"`
	StartTrigger        types.String                            `tfsdk:"start_trigger"`
	PackageRequirement  types.String                            `tfsdk:"package_requirement"`
	Condition           types.String                            `tfsdk:"condition"`
	Properties          types.Map                               `tfsdk:"properties"`
	IsDisabled          types.Bool                              `tfsdk:"is_disabled"`
	IsRequired          types.Bool                              `tfsdk:"is_required"`
	Notes               types.String                            `tfsdk:"notes"`
	WorkerPoolVariable  types.String                            `tfsdk:"worker_pool_variable"`
	PrimaryPackage      *PlatformHubProcessTemplatePackageModel `tfsdk:"primary_package"`
	Packages            types.Map                               `tfsdk:"packages"`
	ExecutionProperties types.Map                               `tfsdk:"execution_properties"`
}

// PlatformHubProcessTemplatePackageModel is a process step package reference without its ID, which the server
// does not keep in Git.
type PlatformHubProcessTemplatePackageModel struct {
	PackageID           types.String `tfsdk:"package_id"`
	FeedID              types.String `tfsdk:"feed_id"`
	AcquisitionLocation types.String `tfsdk:"acquisition_location"`
	Version             types.String `tfsdk:"version"`
	Properties          types.Map    `tfsdk:"properties"`
}

func PlatformHubProcessTemplatePackageAttributeTypes() map[string]attr.Type {
	attributeTypes := ProcessStepPackageReferenceAttributeTypes()
	delete(attributeTypes, "id")
	return attributeTypes
}

func PlatformHubProcessTemplatePackageObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: PlatformHubProcessTemplatePackageAttributeTypes()}
}

var platformHubProcessTemplateScopeType = types.SetType{ElemType: types.StringType}

func PlatformHubProcessTemplateParameterValueAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"value":           types.StringType,
		"sensitive_value": types.StringType,
		"scope":           types.MapType{ElemType: platformHubProcessTemplateScopeType},
	}
}

// platformHubProcessTemplateStepAttributes takes the attributes of octopusdeploy_process_step that process templates
// support, so steps are written the same way in both.
func platformHubProcessTemplateStepAttributes() map[string]resourceSchema.Attribute {
	processStep := ProcessStepSchema{}.GetResourceSchema().Attributes
	attributes := map[string]resourceSchema.Attribute{}
	for _, name := range []string{
		"name", "type", "start_trigger", "package_requirement", "condition", "properties",
		"is_disabled", "is_required", "notes", "execution_properties",
	} {
		attributes[name] = processStep[name]
	}

	attributes["name"] = util.ResourceString().
		Required().
		Validators(stringvalidator.LengthAtLeast(1)).
		Description("The name of the step, unique in the template. Octopus makes the step slug from it.").
		Build()
	attributes["type"] = util.ResourceString().
		Required().
		Validators(stringvalidator.LengthAtLeast(1)).
		Description("The action type of the step, such as `Octopus.Script` or `Octopus.TentaclePackage`.").
		Build()
	attributes["worker_pool_variable"] = util.ResourceString().
		Optional().
		Computed().
		Default("").
		Description("The name of the template parameter, with control type `WorkerPool`, that selects the worker pool. Steps that run on a worker need it.").
		Build()

	packageAttributes := resourceActionPackageReferenceAttributes()
	delete(packageAttributes, "id")
	attributes["primary_package"] = resourceSchema.SingleNestedAttribute{
		Description: "Primary package of the step.",
		Attributes:  packageAttributes,
		Optional:    true,
	}
	attributes["packages"] = resourceSchema.MapNestedAttribute{
		Description:  "Package references of the step, keyed by the name of the package reference.",
		Optional:     true,
		Computed:     true,
		Default:      mapdefault.StaticValue(types.MapValueMust(PlatformHubProcessTemplatePackageObjectType(), map[string]attr.Value{})),
		NestedObject: resourceSchema.NestedAttributeObject{Attributes: packageAttributes},
	}
	return attributes
}

func (p PlatformHubProcessTemplateSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages a process template in the Platform Hub Git repository. Octopus stores the template as a file on a branch " +
			"of the repository set in the Platform Hub version control settings, and each create or update is a commit to that branch " +
			"(creating a template with steps, parameters or an icon makes two commits). Terraform reads the template from the branch, " +
			"so changes made to the file in Git show as drift. Terraform owns the whole template: applying writes the configured steps " +
			"and parameters and removes anything else, including the step settings this resource does not support yet. " +
			"Manage a template either with Terraform or by editing it in Git, not both. " +
			"Steps use the attributes of `octopusdeploy_process_step`; not supported yet are child steps (a step with more than one action), " +
			"step conditions on environments, channels or tenant tags, container images, Git dependencies and step slugs (Octopus makes them from the step name). " +
			"Publish versions with `octopusdeploy_platform_hub_process_template_version` and share the template with spaces with " +
			"`octopusdeploy_platform_hub_process_template_share`. " +
			"Destroying this resource deletes the template from the branch the way Octopus does, and never unshares it. " +
			"With the `retiring-templates-and-policies` feature toggle on, Octopus deletes the file and the versions published from the branch, " +
			"and refuses while the template is shared with any space or used by projects or project templates: destroy the " +
			"`octopusdeploy_platform_hub_process_template_share` first (Terraform does this when it refers to this resource's `slug`). " +
			"Without the toggle, Octopus only deletes the file: the template stays shared and its published versions stay in Octopus, and Terraform warns about both.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this process template, `<git_ref>:<slug>`.").
				Build(),
			"git_ref": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(platformHubGitRefRequiresReplace(platformHubTemplateGitRefWarning)).
				Description("The branch of the Platform Hub repository to write the template to and read it from, such as `main` or `refs/heads/main`. The branch must exist and must not be protected in the Platform Hub version control settings. Changing it to another branch replaces the resource: Terraform deletes it from the old branch and creates it on the new one. Writing the same branch another way, such as `main` and `refs/heads/main`, does not.").
				Build(),
			"slug": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The slug of this process template, also its file name. Octopus makes it from the name when the template is created and keeps it when the name changes.").
				Build(),
			"name": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The name of this process template.").
				Build(),
			"description": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The description of this process template.").
				Build(),
			"icon": resourceSchema.SingleNestedAttribute{
				Description: "The icon shown for this process template.",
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
			},
			"parameters": resourceSchema.ListNestedAttribute{
				Description: "The parameters that projects using the template provide values for. Steps refer to a parameter by its name, as a variable (`#{Name}`) or in `worker_pool_variable`.",
				Optional:    true,
				Computed:    true,
				Default:     listdefault.StaticValue(types.ListValueMust(types.ObjectType{AttrTypes: platformHubProcessTemplateParameterAttributeTypes()}, []attr.Value{})),
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: map[string]resourceSchema.Attribute{
						"name": util.ResourceString().
							Required().
							Validators(stringvalidator.LengthAtLeast(1)).
							Description("The name of the parameter, unique in the template. It must not start with `Octopus.Action.`.").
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
						"is_optional": util.ResourceBool().
							Optional().
							Computed().
							Default(false).
							Description("Whether projects can leave the parameter without a value.").
							Build(),
						"display_settings": util.ResourceMap(types.StringType).
							Required().
							Description("The display settings of the parameter. `Octopus.ControlType` sets its type, one of `SingleLineText`, `MultiLineText`, `Select`, `Checkbox`, `Sensitive`, `Certificate`, `WorkerPool`, `Feed`, `Package`, `StepName`, `TargetTags`, `Environments`, `TenantTags`, `Teams`, `Channels`, `Project`, `AmazonWebServicesAccount`, `AzureAccount`, `GoogleCloudAccount`, `GenericOidcAccount` or `UsernamePasswordAccount`. A `Select` parameter lists its options in `Octopus.SelectOptions`, one `value|label` per line.").
							Build(),
						"default_values": resourceSchema.ListNestedAttribute{
							Description: "The default values of the parameter. `SingleLineText`, `MultiLineText`, `Select`, `Checkbox`, `Sensitive` and `Certificate` parameters take at most one default value, without a scope. " +
								"Account parameters take several, each with its own scope. The other control types take none.",
							Optional: true,
							Computed: true,
							Default:  listdefault.StaticValue(types.ListValueMust(types.ObjectType{AttrTypes: PlatformHubProcessTemplateParameterValueAttributeTypes()}, []attr.Value{})),
							NestedObject: resourceSchema.NestedAttributeObject{
								Attributes: map[string]resourceSchema.Attribute{
									"value": util.ResourceString().
										Optional().
										Computed().
										Default("").
										Description("The value. For an account parameter, the ID of a Platform Hub account; for a `Certificate` parameter, the ID of a Platform Hub certificate. Leave it empty for a `Sensitive` parameter and set `sensitive_value`.").
										Build(),
									"sensitive_value": util.ResourceString().
										Optional().
										Sensitive().
										Description("The value of a `Sensitive` parameter. Octopus keeps it out of Git and never returns it, so Terraform cannot detect changes made to it outside Terraform.").
										Build(),
									"scope": util.ResourceMap(platformHubProcessTemplateScopeType).
										Optional().
										Computed().
										DefaultEmpty().
										Description("The scope of the value, keyed by scope field. Scope an account parameter value to environments with `Environment`, listing each environment as `<space ID>/<environment ID>`, such as `Spaces-1/Environments-1`.").
										Build(),
								},
							},
						},
					},
				},
			},
			"steps": resourceSchema.ListNestedAttribute{
				Description: "The steps of the template, in the order they run. They use the attributes of `octopusdeploy_process_step`.",
				Optional:    true,
				Computed:    true,
				Default:     listdefault.StaticValue(types.ListValueMust(types.ObjectType{AttrTypes: platformHubProcessTemplateStepAttributeTypes()}, []attr.Value{})),
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: platformHubProcessTemplateStepAttributes(),
				},
			},
			"change_description": util.ResourceString().
				Optional().
				Description("The commit message for the commits Terraform makes, including the one that deletes the template on destroy. Octopus writes its own message when not set. Changing only this does not make a commit.").
				Build(),
			"delete_all_versions": util.ResourceBool().
				Optional().
				Computed().
				Default(false).
				Description("Whether destroying the template also deletes the versions published from other branches, tags and commits, including deleted branches and tags, and not only those published from `git_ref`. " +
					"Octopus only allows it when `git_ref` is the default branch and the `retiring-templates-and-policies` feature toggle is on, and fails the destroy otherwise. " +
					"Apply the change before destroying; changing only this does not make a commit.").
				Build(),
		},
	}
}

func platformHubProcessTemplateParameterAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":             types.StringType,
		"label":            types.StringType,
		"help_text":        types.StringType,
		"is_optional":      types.BoolType,
		"display_settings": types.MapType{ElemType: types.StringType},
		"default_values":   types.ListType{ElemType: types.ObjectType{AttrTypes: PlatformHubProcessTemplateParameterValueAttributeTypes()}},
	}
}

func platformHubProcessTemplateStepAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":                 types.StringType,
		"type":                 types.StringType,
		"start_trigger":        types.StringType,
		"package_requirement":  types.StringType,
		"condition":            types.StringType,
		"properties":           types.MapType{ElemType: types.StringType},
		"is_disabled":          types.BoolType,
		"is_required":          types.BoolType,
		"notes":                types.StringType,
		"worker_pool_variable": types.StringType,
		"primary_package":      PlatformHubProcessTemplatePackageObjectType(),
		"packages":             types.MapType{ElemType: PlatformHubProcessTemplatePackageObjectType()},
		"execution_properties": types.MapType{ElemType: types.StringType},
	}
}

func (p PlatformHubProcessTemplateSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
