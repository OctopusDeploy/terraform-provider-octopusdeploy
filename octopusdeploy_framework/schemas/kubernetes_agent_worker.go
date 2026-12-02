package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const KubernetesAgentWorkerResourceName = "kubernetes_agent_worker"
const KubernetesAgentWorkersDataSourceName = "kubernetes_agent_workers"

type KubernetesAgentWorkerSchema struct{}

var _ EntitySchema = KubernetesAgentWorkerSchema{}

type KubernetesAgentWorkerResourceModel struct {
	SpaceID                  types.String `tfsdk:"space_id"`
	Name                     types.String `tfsdk:"name"`
	CommunicationMode        types.String `tfsdk:"communication_mode"`
	MachinePolicyID          types.String `tfsdk:"machine_policy_id"`
	Thumbprint               types.String `tfsdk:"thumbprint"`
	Uri                      types.String `tfsdk:"uri"`
	UpgradeLocked            types.Bool   `tfsdk:"upgrade_locked"`
	IsDisabled               types.Bool   `tfsdk:"is_disabled"`
	WorkerPoolIDs            types.List   `tfsdk:"worker_pool_ids"`
	AgentVersion             types.String `tfsdk:"agent_version"`
	AgentTentacleVersion     types.String `tfsdk:"agent_tentacle_version"`
	AgentUpgradeStatus       types.String `tfsdk:"agent_upgrade_status"`
	AgentHelmReleaseName     types.String `tfsdk:"agent_helm_release_name"`
	AgentKubernetesNamespace types.String `tfsdk:"agent_kubernetes_namespace"`

	ResourceModel
}

type KubernetesAgentWorkersDataSourceModel struct {
	ID                     types.String `tfsdk:"id"`
	HealthStatuses         types.List   `tfsdk:"health_statuses"`
	IDs                    types.List   `tfsdk:"ids"`
	IsDisabled             types.Bool   `tfsdk:"is_disabled"`
	KubernetesAgentWorkers types.List   `tfsdk:"kubernetes_agent_workers"`
	Name                   types.String `tfsdk:"name"`
	PartialName            types.String `tfsdk:"partial_name"`
	Roles                  types.List   `tfsdk:"roles"`
	ShellNames             types.List   `tfsdk:"shell_names"`
	Skip                   types.Int64  `tfsdk:"skip"`
	SpaceID                types.String `tfsdk:"space_id"`
	Take                   types.Int64  `tfsdk:"take"`
	Thumbprint             types.String `tfsdk:"thumbprint"`
}

func (k KubernetesAgentWorkerSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages Kubernetes agent workers in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": GetIdResourceSchema(),
			"space_id": resourceSchema.StringAttribute{
				Description: "The space ID associated with this resource.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": GetNameResourceSchema(true),
			"communication_mode": resourceSchema.StringAttribute{
				Description: "The communication mode used by the Kubernetes agent to communicate with Octopus Server. Currently, the only supported value is 'Polling'.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("Polling"),
				Validators: []validator.String{
					stringvalidator.OneOf("Polling"),
				},
			},
			"machine_policy_id": resourceSchema.StringAttribute{
				Description: "Optional ID of the machine policy that the Kubernetes agent will use. If not provided the default machine policy will be used.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"thumbprint": resourceSchema.StringAttribute{
				Description: "The thumbprint of the Kubernetes agent's certificate used by server to verify the identity of the agent. This is the same thumbprint that was used when installing the agent.",
				Required:    true,
			},
			"uri": resourceSchema.StringAttribute{
				Description: "The URI of the Kubernetes agent's used by the server to queue messages. This is the same subscription uri that was used when installing the agent. Casing is not significant; Octopus Server stores the URI with a lowercase host.",
				Required:    true,
			},
			"upgrade_locked": resourceSchema.BoolAttribute{
				Description: "If enabled the Kubernetes agent will not automatically upgrade and will stay on the currently installed version, even if the associated machine policy is configured to automatically upgrade.",
				Optional:    true,
			},
			"is_disabled": resourceSchema.BoolAttribute{
				Description: "Whether the Kubernetes agent is disabled. If the agent is disabled, it will not be included in any deployments.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"worker_pool_ids": resourceSchema.ListAttribute{
				Description: "A list of worker pool Ids specifying the pools in which this worker belongs",
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
			},
			"agent_version": resourceSchema.StringAttribute{
				Description: "Current Helm chart version of the agent.",
				Computed:    true,
			},
			"agent_tentacle_version": resourceSchema.StringAttribute{
				Description: "Current Tentacle version of the agent",
				Computed:    true,
			},
			"agent_upgrade_status": resourceSchema.StringAttribute{
				Description: "Current upgrade availability status of the agent. One of 'NoUpgrades', 'UpgradeAvailable', 'UpgradeSuggested', 'UpgradeRequired'",
				Computed:    true,
			},
			"agent_helm_release_name": resourceSchema.StringAttribute{
				Description: "Name of the Helm release that the agent belongs to.",
				Computed:    true,
			},
			"agent_kubernetes_namespace": resourceSchema.StringAttribute{
				Description: "Name of the Kubernetes namespace where the agent is installed.",
				Computed:    true,
			},
		},
	}
}

func (k KubernetesAgentWorkerSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing kubernetes agent workers.",
		Attributes: map[string]datasourceSchema.Attribute{
			"health_statuses": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of health statuses of resources. Valid health statuses are `HasWarnings`, `Healthy`, `Unavailable`, `Unhealthy`, or `Unknown`.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"id": datasourceSchema.StringAttribute{
				Description: "An auto-generated identifier that includes the timestamp when this data source was last modified.",
				Computed:    true,
			},
			"ids": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of IDs.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"is_disabled": datasourceSchema.BoolAttribute{
				Description: "A filter to search by the disabled status of a resource.",
				Optional:    true,
			},
			"kubernetes_agent_workers": datasourceSchema.ListAttribute{
				Description: "A list of kubernetes agent workers that match the filter(s).",
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: KubernetesAgentWorkerObjectType()},
			},
			"name": datasourceSchema.StringAttribute{
				Description: "A filter to search by name.",
				Optional:    true,
			},
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"roles": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of role IDs.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"shell_names": datasourceSchema.ListAttribute{
				Description: "A list of shell names to match in the query and/or search",
				ElementType: types.StringType,
				Optional:    true,
			},
			"skip": datasourceSchema.Int64Attribute{
				Description: "A filter to specify the number of items to skip in the response.",
				Optional:    true,
			},
			"space_id": datasourceSchema.StringAttribute{
				Description: "The space ID associated with this resource.",
				Optional:    true,
				Computed:    true,
			},
			"take": datasourceSchema.Int64Attribute{
				Description: "A filter to specify the number of items to take (or return) in the response.",
				Optional:    true,
			},
			"thumbprint": datasourceSchema.StringAttribute{
				Description: "The thumbprint of the deployment target to match in the query and/or search",
				Optional:    true,
			},
		},
	}
}

func KubernetesAgentWorkerObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"agent_helm_release_name":    types.StringType,
		"agent_kubernetes_namespace": types.StringType,
		"agent_tentacle_version":     types.StringType,
		"agent_upgrade_status":       types.StringType,
		"agent_version":              types.StringType,
		"communication_mode":         types.StringType,
		"id":                         types.StringType,
		"is_disabled":                types.BoolType,
		"machine_policy_id":          types.StringType,
		"name":                       types.StringType,
		"space_id":                   types.StringType,
		"thumbprint":                 types.StringType,
		"upgrade_locked":             types.BoolType,
		"uri":                        types.StringType,
		"worker_pool_ids":            types.ListType{ElemType: types.StringType},
	}
}
