package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PollingTentacleWorkerResourceName = "polling_tentacle_worker"

type PollingTentacleWorkerSchema struct{}

var _ EntitySchema = PollingTentacleWorkerSchema{}

func (m PollingTentacleWorkerSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages a polling tentacle worker in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id":   GetIdResourceSchema(),
			"name": GetNameResourceSchema(true),
			"space_id": resourceSchema.StringAttribute{
				Description: "The space ID associated with this polling tentacle worker.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"is_disabled":       GetOptionalBooleanResourceAttribute("When disabled, worker will not be included in any deployments", false),
			"machine_policy_id": GetRequiredStringResourceSchema("Select the machine policy"),
			"uri": resourceSchema.StringAttribute{
				Description: "The polling subscription URI that the Tentacle uses to queue messages, such as `poll://abcdef0123456789/`. Casing is not significant; Octopus Server stores the URI with a lowercase host.",
				Required:    true,
			},
			"thumbprint":     GetRequiredStringResourceSchema("The X509 certificate thumbprint that securely identifies the Tentacle"),
			"upgrade_locked": GetOptionalBooleanResourceAttribute("When enabled, the Tentacle will not be upgraded automatically, even if the machine policy is set to upgrade Tentacles.", false),
			"worker_pool_ids": resourceSchema.SetAttribute{
				ElementType: types.StringType,
				Description: "Select at least one worker pool for the worker",
				Required:    true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
			},
		},
	}
}

func (m PollingTentacleWorkerSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

type PollingTentacleWorkerResourceModel struct {
	Name            types.String `tfsdk:"name"`
	SpaceID         types.String `tfsdk:"space_id"`
	IsDisabled      types.Bool   `tfsdk:"is_disabled"`
	WorkerPoolIDs   types.Set    `tfsdk:"worker_pool_ids"`
	MachinePolicyID types.String `tfsdk:"machine_policy_id"`
	Uri             types.String `tfsdk:"uri"`
	Thumbprint      types.String `tfsdk:"thumbprint"`
	UpgradeLocked   types.Bool   `tfsdk:"upgrade_locked"`

	ResourceModel
}
