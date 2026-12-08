package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	PlatformHubProjectTemplateChannelResourceName   = "platform_hub_project_template_channel"
	PlatformHubProjectTemplateLifecycleResourceName = "platform_hub_project_template_lifecycle"
)

type PlatformHubProjectTemplateChannelSchema struct{}
type PlatformHubProjectTemplateLifecycleSchema struct{}

var _ EntitySchema = PlatformHubProjectTemplateChannelSchema{}
var _ EntitySchema = PlatformHubProjectTemplateLifecycleSchema{}

type PlatformHubProjectTemplateChannelModel struct {
	GitRef            types.String `tfsdk:"git_ref"`
	TemplateSlug      types.String `tfsdk:"template_slug"`
	Name              types.String `tfsdk:"name"`
	Slug              types.String `tfsdk:"slug"`
	Description       types.String `tfsdk:"description"`
	Lifecycle         types.String `tfsdk:"lifecycle_slug"`
	IsDefault         types.Bool   `tfsdk:"is_default"`
	TenantTags        types.Set    `tfsdk:"tenant_tags"`
	ChangeDescription types.String `tfsdk:"change_description"`

	ResourceModel
}

type PlatformHubProjectTemplateLifecycleModel struct {
	GitRef                  types.String                                    `tfsdk:"git_ref"`
	TemplateSlug            types.String                                    `tfsdk:"template_slug"`
	Name                    types.String                                    `tfsdk:"name"`
	Slug                    types.String                                    `tfsdk:"slug"`
	Description             types.String                                    `tfsdk:"description"`
	ReleaseRetentionPolicy  types.Object                                    `tfsdk:"release_retention_policy"`
	TentacleRetentionPolicy types.Object                                    `tfsdk:"tentacle_retention_policy"`
	Phases                  []PlatformHubProjectTemplateLifecyclePhaseModel `tfsdk:"phases"`
	ChangeDescription       types.String                                    `tfsdk:"change_description"`

	ResourceModel
}

type PlatformHubProjectTemplateLifecyclePhaseModel struct {
	Name                               types.String `tfsdk:"name"`
	AutomaticEnvironments              types.List   `tfsdk:"automatic_environments"`
	ManualEnvironments                 types.List   `tfsdk:"manual_environments"`
	MinimumEnvironmentsBeforePromotion types.Int64  `tfsdk:"minimum_environments_before_promotion"`
	IsOptionalPhase                    types.Bool   `tfsdk:"is_optional_phase"`
	IsPriorityPhase                    types.Bool   `tfsdk:"is_priority_phase"`
}

type PlatformHubRetentionPolicyModel struct {
	ShouldKeepForever types.Bool   `tfsdk:"should_keep_forever"`
	QuantityToKeep    types.Int64  `tfsdk:"quantity_to_keep"`
	Unit              types.String `tfsdk:"unit"`
}

func PlatformHubRetentionPolicyAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"should_keep_forever": types.BoolType,
		"quantity_to_keep":    types.Int64Type,
		"unit":                types.StringType,
	}
}

func (p PlatformHubProjectTemplateChannelSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages a channel of a Platform Hub project template. Projects created from a template that manages channels and lifecycles get its channels. " +
			"Octopus stores the channel in the template's folder on a branch of the Platform Hub repository, and each change is a commit to that branch; changes made in Git show as drift. " +
			"Octopus creates every such template with a default channel, which can be imported. Package version rules, Git reference rules and custom fields are not supported yet; " +
			"Terraform keeps whatever the channel has. Needs the `" + ProjectTemplateLifecyclesFeatureToggle + "` feature toggle.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this channel, `<git_ref>:<template_slug>:<slug>`.").
				Build(),
			"git_ref":       platformHubGitRefAttribute("the channel"),
			"template_slug": platformHubProjectTemplateSlugAttribute(),
			"name": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The name of the channel.").
				Build(),
			"slug": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The slug of the channel. Octopus makes it from the name when the channel is created.").
				Build(),
			"description": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The description of the channel.").
				Build(),
			"lifecycle_slug": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The slug of the template lifecycle the channel uses. Empty uses the template's lifecycle.").
				Build(),
			"is_default": util.ResourceBool().
				Optional().
				Computed().
				Default(false).
				Description("Whether the channel is the default channel of projects created from the template.").
				Build(),
			"tenant_tags": util.ResourceSet(types.StringType).
				Optional().
				Computed().
				DefaultEmpty().
				Description("Names of template parameters with control type `TenantTags` whose tenant tags restrict the channel.").
				Build(),
			"change_description": platformHubChangeDescriptionAttribute("the channel"),
		},
	}
}

func (p PlatformHubProjectTemplateChannelSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

// platformHubKeepForeverRetentionPolicy is what Octopus stores for a lifecycle without a retention policy. It is the
// default, so removing the attribute from the configuration goes back to keeping everything.
func platformHubKeepForeverRetentionPolicy() types.Object {
	return types.ObjectValueMust(PlatformHubRetentionPolicyAttributeTypes(), map[string]attr.Value{
		"should_keep_forever": types.BoolValue(true),
		"quantity_to_keep":    types.Int64Value(0),
		"unit":                types.StringValue("Items"),
	})
}

func platformHubRetentionPolicyAttribute(what string) resourceSchema.SingleNestedAttribute {
	return resourceSchema.SingleNestedAttribute{
		Description: "How long to keep " + what + ". Octopus keeps everything when not set.",
		Optional:    true,
		Computed:    true,
		Default:     objectdefault.StaticValue(platformHubKeepForeverRetentionPolicy()),
		Attributes: map[string]resourceSchema.Attribute{
			"should_keep_forever": util.ResourceBool().
				Required().
				Description("Whether to keep everything.").
				Build(),
			"quantity_to_keep": util.ResourceInt64().
				Optional().
				Computed().
				Default(int64(0)).
				Validators(int64validator.AtLeast(0)).
				Description("How many to keep, when `should_keep_forever` is false.").
				Build(),
			"unit": util.ResourceString().
				Optional().
				Computed().
				Default("Items").
				Validators(stringvalidator.OneOf("Items", "Days")).
				Description("The unit of `quantity_to_keep`: `Items` or `Days`.").
				Build(),
		},
	}
}

func (p PlatformHubProjectTemplateLifecycleSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages a lifecycle of a Platform Hub project template. Projects created from a template that manages channels and lifecycles get its lifecycles. " +
			"Unlike a space lifecycle, its phases list names of template parameters with control type `Environments` rather than environment IDs. " +
			"Octopus stores the lifecycle in the template's folder on a branch of the Platform Hub repository, and each change is a commit to that branch; changes made in Git show as drift. " +
			"Octopus creates every such template with a lifecycle with slug `default`, which can be imported. Octopus will not delete the lifecycle the template uses (its `lifecycle_slug`), so destroying that one only removes it from Terraform state. Phase retention policies are not supported yet. " +
			"Needs the `" + ProjectTemplateLifecyclesFeatureToggle + "` feature toggle.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": util.ResourceString().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The ID of this lifecycle, `<git_ref>:<template_slug>:<slug>`.").
				Build(),
			"git_ref":       platformHubGitRefAttribute("the lifecycle"),
			"template_slug": platformHubProjectTemplateSlugAttribute(),
			"name": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The name of the lifecycle.").
				Build(),
			"slug": util.ResourceString().
				Optional().
				Computed().
				PlanModifiers(stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplaceIfConfigured()).
				Description("The slug of the lifecycle, which channels and the template's `lifecycle_slug` refer to. Octopus makes it from the name when not set.").
				Build(),
			"description": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("The description of the lifecycle.").
				Build(),
			"release_retention_policy":  platformHubRetentionPolicyAttribute("releases"),
			"tentacle_retention_policy": platformHubRetentionPolicyAttribute("extracted packages and files on targets"),
			"phases": resourceSchema.ListNestedAttribute{
				Description: "The phases of the lifecycle, in order. A lifecycle without phases gets a phase for each `Environments` parameter.",
				Optional:    true,
				NestedObject: resourceSchema.NestedAttributeObject{
					Attributes: map[string]resourceSchema.Attribute{
						"name": util.ResourceString().
							Required().
							Validators(stringvalidator.LengthAtLeast(1)).
							Description("The name of the phase.").
							Build(),
						"automatic_environments": util.ResourceList(types.StringType).
							Optional().
							Computed().
							DefaultEmpty().
							Description("Names of `Environments` parameters whose environments releases deploy to automatically.").
							Build(),
						"manual_environments": util.ResourceList(types.StringType).
							Optional().
							Computed().
							DefaultEmpty().
							Description("Names of `Environments` parameters whose environments releases can be deployed to.").
							Build(),
						"minimum_environments_before_promotion": util.ResourceInt64().
							Optional().
							Computed().
							Default(int64(0)).
							Description("How many environments of the phase must be deployed to before the next phase. 0 means all.").
							Build(),
						"is_optional_phase": util.ResourceBool().
							Optional().
							Computed().
							Default(false).
							Description("Whether releases can skip the phase.").
							Build(),
						"is_priority_phase": util.ResourceBool().
							Optional().
							Computed().
							Default(false).
							Description("Whether deployments in the phase are prioritised.").
							Build(),
					},
				},
			},
			"change_description": platformHubChangeDescriptionAttribute("the lifecycle"),
		},
	}
}

func (p PlatformHubProjectTemplateLifecycleSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
