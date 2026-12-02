package schemas

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The Kubernetes agent deployment target (octopusdeploy/schema_kubernetes_agent_deployment_target.go in the SDK). Unlike
// the other deployment targets it never had the shared deployment target attributes or an endpoint block.

const KubernetesAgentDeploymentTargetCommunicationStyle = "KubernetesTentacle"

type KubernetesAgentDeploymentTargetSchema struct{}

var _ EntitySchema = KubernetesAgentDeploymentTargetSchema{}

type KubernetesAgentDeploymentTargetModel struct {
	AgentHelmReleaseName            types.String `tfsdk:"agent_helm_release_name"`
	AgentKubernetesNamespace        types.String `tfsdk:"agent_kubernetes_namespace"`
	AgentTentacleVersion            types.String `tfsdk:"agent_tentacle_version"`
	AgentUpgradeStatus              types.String `tfsdk:"agent_upgrade_status"`
	AgentVersion                    types.String `tfsdk:"agent_version"`
	CommunicationMode               types.String `tfsdk:"communication_mode"`
	DefaultNamespace                types.String `tfsdk:"default_namespace"`
	Environments                    types.List   `tfsdk:"environments"`
	IsDisabled                      types.Bool   `tfsdk:"is_disabled"`
	MachinePolicyID                 types.String `tfsdk:"machine_policy_id"`
	Name                            types.String `tfsdk:"name"`
	Roles                           types.List   `tfsdk:"roles"`
	SpaceID                         types.String `tfsdk:"space_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`
	Thumbprint                      types.String `tfsdk:"thumbprint"`
	UpgradeLocked                   types.Bool   `tfsdk:"upgrade_locked"`
	URI                             types.String `tfsdk:"uri"`

	ResourceModel
}

type KubernetesAgentDeploymentTargetsDataSourceModel struct {
	KubernetesAgentDeploymentTargets types.List `tfsdk:"kubernetes_agent_deployment_targets"`

	DeploymentTargetsQueryModel
}

const (
	kubernetesAgentCommunicationModeDescription   = "The communication mode used by the Kubernetes agent to communicate with Octopus Server. Currently, the only supported value is 'Polling'."
	kubernetesAgentDefaultNamespaceDescription    = "Optional default namespace that will be used when using Kubernetes deployment steps, can be overrides within step configurations."
	kubernetesAgentEnvironmentsDescription        = "A list of environment IDs this Kubernetes agent can deploy to."
	kubernetesAgentIsDisabledDescription          = "Whether the Kubernetes agent is disabled. If the agent is disabled, it will not be included in any deployments."
	kubernetesAgentMachinePolicyIDDescription     = "Optional ID of the machine policy that the Kubernetes agent will use. If not provided the default machine policy will be used."
	kubernetesAgentRolesDescription               = "A list of target roles that are associated to this Kubernetes agent."
	kubernetesAgentThumbprintDescription          = "The thumbprint of the Kubernetes agent's certificate used by server to verify the identity of the agent. This is the same thumbprint that was used when installing the agent."
	kubernetesAgentUpgradeLockedDescription       = "If enabled the Kubernetes agent will not automatically upgrade and will stay on the currently installed version, even if the associated machine policy is configured to automatically upgrade."
	kubernetesAgentURIDescription                 = "The URI of the Kubernetes agent's used by the server to queue messages. This is the same subscription uri that was used when installing the agent. Casing is not significant; Octopus Server stores the URI with a lowercase host."
	kubernetesAgentVersionDescription             = "Current Helm chart version of the agent."
	kubernetesAgentTentacleVersionDescription     = "Current Tentacle version of the agent"
	kubernetesAgentUpgradeStatusDescription       = "Current upgrade availability status of the agent. One of 'NoUpgrades', 'UpgradeAvailable', 'UpgradeSuggested', 'UpgradeRequired'"
	kubernetesAgentHelmReleaseNameDescription     = "Name of the Helm release that the agent belongs to."
	kubernetesAgentKubernetesNamespaceDescription = "Name of the Kubernetes namespace where the agent is installed."
)

func (s KubernetesAgentDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	computedString := func(description string) resourceSchema.StringAttribute {
		return resourceSchema.StringAttribute{Computed: true, Description: description}
	}

	return resourceSchema.Schema{
		Description: "This resource manages Kubernetes agent deployment targets in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"agent_helm_release_name":    computedString(kubernetesAgentHelmReleaseNameDescription),
			"agent_kubernetes_namespace": computedString(kubernetesAgentKubernetesNamespaceDescription),
			"agent_tentacle_version":     computedString(kubernetesAgentTentacleVersionDescription),
			"agent_upgrade_status":       computedString(kubernetesAgentUpgradeStatusDescription),
			"agent_version":              computedString(kubernetesAgentVersionDescription),
			"communication_mode": resourceSchema.StringAttribute{
				Computed:    true,
				Default:     stringdefault.StaticString("Polling"),
				Description: kubernetesAgentCommunicationModeDescription,
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("Polling")},
			},
			"default_namespace": resourceSchema.StringAttribute{
				Computed:      true,
				Description:   kubernetesAgentDefaultNamespaceDescription,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"environments": resourceSchema.ListAttribute{
				Description: kubernetesAgentEnvironmentsDescription,
				ElementType: types.StringType,
				Required:    true,
				Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
			},
			"id": GetIdResourceSchema(),
			"is_disabled": resourceSchema.BoolAttribute{
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: kubernetesAgentIsDisabledDescription,
				Optional:    true,
			},
			"machine_policy_id": resourceSchema.StringAttribute{
				Computed:      true,
				Description:   kubernetesAgentMachinePolicyIDDescription,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": GetNameResourceSchema(true),
			"roles": resourceSchema.ListAttribute{
				Description: kubernetesAgentRolesDescription,
				ElementType: types.StringType,
				Required:    true,
				Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
			},
			"space_id":                          GetDeploymentTargetSpaceIdResourceSchema(),
			"tenanted_deployment_participation": GetDeploymentTargetTenantedDeploymentParticipationResourceSchema(),
			"tenants":                           GetDeploymentTargetTenantsResourceSchema(),
			"tenant_tags":                       GetDeploymentTargetTenantTagsResourceSchema(),
			"thumbprint": resourceSchema.StringAttribute{
				Description: kubernetesAgentThumbprintDescription,
				Required:    true,
			},
			"upgrade_locked": resourceSchema.BoolAttribute{
				Description: kubernetesAgentUpgradeLockedDescription,
				Optional:    true,
			},
			"uri": resourceSchema.StringAttribute{
				Description: kubernetesAgentURIDescription,
				Required:    true,
			},
		},
	}
}

func (s KubernetesAgentDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["kubernetes_agent_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of kubernetes agent deployment targets that match the filter(s).",
		GetKubernetesAgentDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing kubernetes agent deployment targets.",
		Attributes:  attributes,
	}
}

// ExpandKubernetesAgentDeploymentTarget ports the SDK's expandKubernetesAgentDeploymentTarget.
func ExpandKubernetesAgentDeploymentTarget(model KubernetesAgentDeploymentTargetModel) *machines.DeploymentTarget {
	uri, _ := url.Parse(model.URI.ValueString())
	thumbprint := model.Thumbprint.ValueString()
	endpoint := machines.NewKubernetesTentacleEndpoint(uri, thumbprint, model.UpgradeLocked.ValueBool(), model.CommunicationMode.ValueString(), model.DefaultNamespace.ValueString())

	deploymentTarget := machines.NewDeploymentTarget(model.Name.ValueString(), endpoint, util.ExpandStringList(model.Environments), util.ExpandStringList(model.Roles))
	deploymentTarget.IsDisabled = model.IsDisabled.ValueBool()
	deploymentTarget.Thumbprint = thumbprint
	deploymentTarget.TenantedDeploymentMode = core.TenantedDeploymentMode(model.TenantedDeploymentParticipation.ValueString())
	deploymentTarget.TenantIDs = expandStringListOrEmpty(model.Tenants)
	deploymentTarget.TenantTags = expandStringListOrEmpty(model.TenantTags)
	deploymentTarget.SpaceID = model.SpaceID.ValueString()
	deploymentTarget.MachinePolicyID = model.MachinePolicyID.ValueString()
	return deploymentTarget
}

// kubernetesAgentValues holds what the SDK flattened for both the resource and the data source. The agent details are
// empty until the agent reports them.
type kubernetesAgentValues struct {
	communicationMode        string
	defaultNamespace         string
	thumbprint               string
	uri                      string
	agentVersion             string
	agentTentacleVersion     string
	agentUpgradeStatus       string
	agentHelmReleaseName     string
	agentKubernetesNamespace string
}

func getKubernetesAgentValues(deploymentTarget *machines.DeploymentTarget) (kubernetesAgentValues, error) {
	var values kubernetesAgentValues
	endpoint, ok := deploymentTarget.Endpoint.(*machines.KubernetesTentacleEndpoint)
	if !ok || endpoint == nil {
		return values, fmt.Errorf("deployment target %s is not a Kubernetes agent", deploymentTarget.GetID())
	}

	values.defaultNamespace = endpoint.DefaultNamespace
	if configuration := endpoint.TentacleEndpointConfiguration; configuration != nil {
		values.communicationMode = configuration.CommunicationMode
		values.thumbprint = configuration.Thumbprint
		if configuration.URI != nil {
			values.uri = configuration.URI.String()
		}
	}
	if details := endpoint.KubernetesAgentDetails; details != nil {
		values.agentVersion = details.AgentVersion
		values.agentTentacleVersion = details.TentacleVersion
		values.agentUpgradeStatus = details.UpgradeStatus
		values.agentHelmReleaseName = details.HelmReleaseName
		values.agentKubernetesNamespace = details.KubernetesNamespace
	}
	return values, nil
}

// FlattenKubernetesAgentDeploymentTarget writes an API Kubernetes agent target into the model, which holds the plan
// (refresh false) or the prior state (refresh true). After create or update, known planned values are kept and only
// unknown values come from the API; on read every value comes from the API.
//
// Like the SDK, a URI that only differs in casing keeps the prior (configured) value, and upgrade_locked is never read
// back from the server.
func FlattenKubernetesAgentDeploymentTarget(model *KubernetesAgentDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	values, err := getKubernetesAgentValues(deploymentTarget)
	if err != nil {
		diags.AddError("unable to read the Kubernetes agent deployment target", err.Error())
		return diags
	}

	uri := types.StringValue(values.uri)
	if !model.URI.IsNull() && !model.URI.IsUnknown() && strings.EqualFold(model.URI.ValueString(), values.uri) {
		uri = model.URI
	}

	model.ID = types.StringValue(deploymentTarget.GetID())
	model.AgentHelmReleaseName = types.StringValue(values.agentHelmReleaseName)
	model.AgentKubernetesNamespace = types.StringValue(values.agentKubernetesNamespace)
	model.AgentTentacleVersion = types.StringValue(values.agentTentacleVersion)
	model.AgentUpgradeStatus = types.StringValue(values.agentUpgradeStatus)
	model.AgentVersion = types.StringValue(values.agentVersion)
	model.CommunicationMode = ValueAfterApply(refresh, model.CommunicationMode, types.StringValue(values.communicationMode))
	model.DefaultNamespace = ValueAfterApply(refresh, model.DefaultNamespace, types.StringValue(values.defaultNamespace))
	model.Environments = ValueAfterApply(refresh, model.Environments, util.StringListKeepingOrder(model.Environments, deploymentTarget.EnvironmentIDs))
	model.IsDisabled = ValueAfterApply(refresh, model.IsDisabled, types.BoolValue(deploymentTarget.IsDisabled))
	model.MachinePolicyID = ValueAfterApply(refresh, model.MachinePolicyID, types.StringValue(deploymentTarget.MachinePolicyID))
	model.Name = ValueAfterApply(refresh, model.Name, types.StringValue(deploymentTarget.Name))
	model.Roles = ValueAfterApply(refresh, model.Roles, util.StringListKeepingOrder(model.Roles, deploymentTarget.Roles))
	model.SpaceID = ValueAfterApply(refresh, model.SpaceID, types.StringValue(deploymentTarget.SpaceID))
	model.TenantedDeploymentParticipation = ValueAfterApply(refresh, model.TenantedDeploymentParticipation, types.StringValue(string(deploymentTarget.TenantedDeploymentMode)))
	model.Tenants = ValueAfterApply(refresh, model.Tenants, util.StringListKeepingOrder(model.Tenants, deploymentTarget.TenantIDs))
	model.TenantTags = ValueAfterApply(refresh, model.TenantTags, util.StringListKeepingOrder(model.TenantTags, deploymentTarget.TenantTags))
	model.Thumbprint = ValueAfterApply(refresh, model.Thumbprint, types.StringValue(values.thumbprint))
	model.URI = ValueAfterApply(refresh, model.URI, uri)
	return diags
}

func GetKubernetesAgentDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	stringList := types.ListType{ElemType: types.StringType}
	return map[string]attr.Type{
		"agent_helm_release_name":           types.StringType,
		"agent_kubernetes_namespace":        types.StringType,
		"agent_tentacle_version":            types.StringType,
		"agent_upgrade_status":              types.StringType,
		"agent_version":                     types.StringType,
		"communication_mode":                types.StringType,
		"default_namespace":                 types.StringType,
		"environments":                      stringList,
		"id":                                types.StringType,
		"is_disabled":                       types.BoolType,
		"machine_policy_id":                 types.StringType,
		"name":                              types.StringType,
		"roles":                             stringList,
		"space_id":                          types.StringType,
		"tenanted_deployment_participation": types.StringType,
		"tenants":                           stringList,
		"tenant_tags":                       stringList,
		"thumbprint":                        types.StringType,
		"upgrade_locked":                    types.BoolType,
		"uri":                               types.StringType,
	}
}

func FlattenKubernetesAgentDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	attributeTypes := GetKubernetesAgentDeploymentTargetElementAttributeTypes()
	values, err := getKubernetesAgentValues(deploymentTarget)
	if err != nil {
		diags.AddError("unable to read the Kubernetes agent deployment target", err.Error())
		return types.ObjectNull(attributeTypes), diags
	}

	object, objectDiags := types.ObjectValue(attributeTypes, map[string]attr.Value{
		"agent_helm_release_name":           types.StringValue(values.agentHelmReleaseName),
		"agent_kubernetes_namespace":        types.StringValue(values.agentKubernetesNamespace),
		"agent_tentacle_version":            types.StringValue(values.agentTentacleVersion),
		"agent_upgrade_status":              types.StringValue(values.agentUpgradeStatus),
		"agent_version":                     types.StringValue(values.agentVersion),
		"communication_mode":                types.StringValue(values.communicationMode),
		"default_namespace":                 types.StringValue(values.defaultNamespace),
		"environments":                      util.FlattenStringList(deploymentTarget.EnvironmentIDs),
		"id":                                types.StringValue(deploymentTarget.GetID()),
		"is_disabled":                       types.BoolValue(deploymentTarget.IsDisabled),
		"machine_policy_id":                 types.StringValue(deploymentTarget.MachinePolicyID),
		"name":                              types.StringValue(deploymentTarget.Name),
		"roles":                             util.FlattenStringList(deploymentTarget.Roles),
		"space_id":                          types.StringValue(deploymentTarget.SpaceID),
		"tenanted_deployment_participation": types.StringValue(string(deploymentTarget.TenantedDeploymentMode)),
		"tenants":                           util.FlattenStringList(deploymentTarget.TenantIDs),
		"tenant_tags":                       util.FlattenStringList(deploymentTarget.TenantTags),
		"thumbprint":                        types.StringValue(values.thumbprint),
		"upgrade_locked":                    types.BoolValue(false), // the SDK never read it, so it reported false
		"uri":                               types.StringValue(values.uri),
	})
	diags.Append(objectDiags...)
	return object, diags
}
