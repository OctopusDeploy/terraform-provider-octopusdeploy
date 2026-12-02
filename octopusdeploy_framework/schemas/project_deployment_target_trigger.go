package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ProjectDeploymentTargetTriggerEventGroups are the event groups accepted by the event_groups attribute.
var ProjectDeploymentTargetTriggerEventGroups = []string{
	"Machine",
	"MachineCritical",
	"MachineAvailableForDeployment",
	"MachineUnavailableForDeployment",
	"MachineHealthChanged",
}

// ProjectDeploymentTargetTriggerEventCategories are the event categories accepted by the event_categories attribute.
var ProjectDeploymentTargetTriggerEventCategories = []string{
	"MachineCleanupFailed",
	"MachineAdded",
	"MachineDeploymentRelatedPropertyWasUpdated",
	"MachineDisabled",
	"MachineEnabled",
	"MachineHealthy",
	"MachineUnavailable",
	"MachineUnhealthy",
	"MachineHasWarnings",
}

type ProjectDeploymentTargetTriggerSchema struct{}

var _ EntitySchema = ProjectDeploymentTargetTriggerSchema{}

func (p ProjectDeploymentTargetTriggerSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Attributes: map[string]resourceSchema.Attribute{
			"id":   GetIdResourceSchema(),
			"name": GetNameResourceSchema(true),
			"project_id": resourceSchema.StringAttribute{
				Description: "The ID of the project to attach the trigger.",
				Required:    true,
			},
			"should_redeploy": resourceSchema.BoolAttribute{
				Description: "Enable to re-deploy to the deployment targets even if they are already up-to-date with the current deployment.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"event_groups": resourceSchema.ListAttribute{
				Description: "Apply event group filters to restrict which deployment targets will actually cause the trigger to fire, and consequently, which deployment targets will be automatically deployed to.",
				ElementType: types.StringType,
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf(ProjectDeploymentTargetTriggerEventGroups...)),
				},
			},
			"event_categories": resourceSchema.ListAttribute{
				Description: "Apply event category filters to restrict which deployment targets will actually cause the trigger to fire, and consequently, which deployment targets will be automatically deployed to.",
				ElementType: types.StringType,
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf(ProjectDeploymentTargetTriggerEventCategories...)),
				},
			},
			"roles": resourceSchema.ListAttribute{
				Description: "Apply event role filters to restrict which deployment targets will actually cause the trigger to fire, and consequently, which deployment targets will be automatically deployed to.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"environment_ids": resourceSchema.ListAttribute{
				Description: "Apply environment id filters to restrict which deployment targets will actually cause the trigger to fire, and consequently, which deployment targets will be automatically deployed to.",
				ElementType: types.StringType,
				Optional:    true,
			},
		},
	}
}

func (p ProjectDeploymentTargetTriggerSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

type ProjectDeploymentTargetTriggerResourceModel struct {
	Name            types.String `tfsdk:"name"`
	ProjectID       types.String `tfsdk:"project_id"`
	ShouldRedeploy  types.Bool   `tfsdk:"should_redeploy"`
	EventGroups     types.List   `tfsdk:"event_groups"`
	EventCategories types.List   `tfsdk:"event_categories"`
	Roles           types.List   `tfsdk:"roles"`
	EnvironmentIDs  types.List   `tfsdk:"environment_ids"`

	ResourceModel
}
