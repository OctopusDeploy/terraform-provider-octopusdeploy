package schemas

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NotWhiteSpaceStringValidator rejects empty and whitespace only strings, like the SDK's validation.StringIsNotWhiteSpace.
func NotWhiteSpaceStringValidator() validator.String {
	return stringvalidator.RegexMatches(regexp.MustCompile(`\S`), "must not be an empty string or whitespace")
}

type ExternalFeedCreateReleaseTriggerSchema struct{}

var _ EntitySchema = ExternalFeedCreateReleaseTriggerSchema{}

func (e ExternalFeedCreateReleaseTriggerSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages External feed triggers (release creation type) in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id":   GetIdResourceSchema(),
			"name": GetNameResourceSchema(true),
			"space_id": resourceSchema.StringAttribute{
				Description: "The space ID associated with the project to attach the trigger.",
				Optional:    true,
				Validators:  []validator.String{NotWhiteSpaceStringValidator()},
			},
			"project_id": resourceSchema.StringAttribute{
				Description: "The ID of the project to attach the trigger.",
				Required:    true,
				Validators:  []validator.String{NotWhiteSpaceStringValidator()},
			},
			"channel_id": resourceSchema.StringAttribute{
				Description: "The ID of the channel in which the release will be created if the action type is CreateRelease.",
				Required:    true,
				Validators:  []validator.String{NotWhiteSpaceStringValidator()},
			},
			"is_disabled": resourceSchema.BoolAttribute{
				Description: "Disables the trigger from being run when set.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
		},
		Blocks: map[string]resourceSchema.Block{
			"package": resourceSchema.ListNestedBlock{
				Description: "List of referenced packages that will cause the trigger to fire. New versions of any of the packages you select will trigger release creation.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"deployment_action_slug": resourceSchema.StringAttribute{Required: true},
						"package_reference":      resourceSchema.StringAttribute{Required: true},
					},
				},
			},
			"primary_package": resourceSchema.ListNestedBlock{
				Description: "List of deployment actions for which the primary packages will cause the trigger to fire. New versions of any of the packages you select will trigger release creation.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"deployment_action_slug": resourceSchema.StringAttribute{Required: true},
					},
				},
			},
		},
	}
}

func (e ExternalFeedCreateReleaseTriggerSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

type ExternalFeedCreateReleaseTriggerResourceModel struct {
	Name           types.String                                          `tfsdk:"name"`
	SpaceID        types.String                                          `tfsdk:"space_id"`
	ProjectID      types.String                                          `tfsdk:"project_id"`
	ChannelID      types.String                                          `tfsdk:"channel_id"`
	IsDisabled     types.Bool                                            `tfsdk:"is_disabled"`
	Package        []ExternalFeedCreateReleaseTriggerPackageModel        `tfsdk:"package"`
	PrimaryPackage []ExternalFeedCreateReleaseTriggerPrimaryPackageModel `tfsdk:"primary_package"`

	ResourceModel
}

type ExternalFeedCreateReleaseTriggerPackageModel struct {
	DeploymentActionSlug types.String `tfsdk:"deployment_action_slug"`
	PackageReference     types.String `tfsdk:"package_reference"`
}

type ExternalFeedCreateReleaseTriggerPrimaryPackageModel struct {
	DeploymentActionSlug types.String `tfsdk:"deployment_action_slug"`
}
