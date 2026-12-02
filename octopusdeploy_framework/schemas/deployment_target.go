package schemas

import (
	"net/url"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Shared code for the deployment target resources (octopusdeploy_*_deployment_target) and their data sources. It
// ports octopusdeploy/schema_deployment_target.go. A target type embeds DeploymentTargetModel in its model, starts its
// schema from GetDeploymentTargetResourceAttributes and adds its own endpoint attributes.

// The SDK filled the endpoint and tentacle_version_details blocks in from the API, which a Framework block cannot do:
// they are kept only as configured now. Read empties them the first time it sees state written by the SDK (see
// util.IsSdkWrittenState), with these functions.

// DropSdkEndpoint empties an endpoint block read from SDK state.
func DropSdkEndpoint() types.List {
	return types.ListNull(GetDeploymentTargetEndpointListType().ElemType)
}

// sdkEndpointAttributes are the endpoint attributes the SDK always wrote. A configured endpoint leaves most of them
// null, so an endpoint holding all of them was filled in by the SDK, for example by a refresh after a rollback.
var sdkEndpointAttributes = []string{
	"aad_client_credential_secret", "aad_credential_type", "aad_user_credential_username", "account_id",
	"applications_directory", "certificate_signature_algorithm", "certificate_store_location",
	"certificate_store_name", "client_certificate_variable", "cloud_service_name", "cluster_certificate",
	"cluster_certificate_path", "communication_style", "connection_endpoint", "container_options",
	"default_worker_pool_id", "dot_net_core_platform", "fingerprint", "host", "id", "namespace", "port",
	"resource_group_name", "running_in_container", "security_mode", "server_certificate_thumbprint",
	"skip_tls_verification", "slot", "storage_account_name", "swap_if_possible", "thumbprint",
	"use_current_instance_count", "web_app_name", "web_app_slot_name", "working_directory",
}

// IsSdkFilledEndpoint reports whether an endpoint block holds every value the SDK wrote.
func IsSdkFilledEndpoint(endpoint types.List) bool {
	values := firstListObject(endpoint)
	if values == nil {
		return false
	}
	for _, name := range sdkEndpointAttributes {
		if value, ok := values[name]; !ok || value.IsNull() || value.IsUnknown() {
			return false
		}
	}
	return true
}

// DropSdkTentacleVersionDetails empties a tentacle_version_details block read from SDK state.
func DropSdkTentacleVersionDetails() types.List {
	return types.ListNull(GetTentacleVersionDetailsListType().ElemType)
}

// The SDK stored "", false or 0 for an optional attribute left out of the configuration. These attributes default to
// that zero value, so state matches the SDK's and removing a value from the configuration resets it, as the SDK did.

func optionalZeroString() resourceSchema.StringAttribute {
	return resourceSchema.StringAttribute{Computed: true, Default: stringdefault.StaticString(""), Optional: true}
}

func optionalZeroBool() resourceSchema.BoolAttribute {
	return resourceSchema.BoolAttribute{Computed: true, Default: booldefault.StaticBool(false), Optional: true}
}

func optionalZeroInt64() resourceSchema.Int64Attribute {
	return resourceSchema.Int64Attribute{Computed: true, Default: int64default.StaticInt64(0), Optional: true}
}

// DeploymentTargetModel holds the attributes every deployment target resource has.
type DeploymentTargetModel struct {
	Environments                    types.List   `tfsdk:"environments"`
	HasLatestCalamari               types.Bool   `tfsdk:"has_latest_calamari"`
	HealthStatus                    types.String `tfsdk:"health_status"`
	IsDisabled                      types.Bool   `tfsdk:"is_disabled"`
	IsInProcess                     types.Bool   `tfsdk:"is_in_process"`
	MachinePolicyID                 types.String `tfsdk:"machine_policy_id"`
	Name                            types.String `tfsdk:"name"`
	OperatingSystem                 types.String `tfsdk:"operating_system"`
	Roles                           types.List   `tfsdk:"roles"`
	ShellName                       types.String `tfsdk:"shell_name"`
	ShellVersion                    types.String `tfsdk:"shell_version"`
	SpaceID                         types.String `tfsdk:"space_id"`
	Status                          types.String `tfsdk:"status"`
	StatusSummary                   types.String `tfsdk:"status_summary"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`
	Thumbprint                      types.String `tfsdk:"thumbprint"`
	URI                             types.String `tfsdk:"uri"`

	ResourceModel
}

// GetDeploymentTargetResourceAttributes returns the attributes every deployment target resource has. Callers add the
// attributes of their endpoint, and may replace entries whose description or flags differ for their type.
//
// Optional + Computed attributes that are sent back to the API keep their prior value when the configuration leaves
// them out, as the SDK did. Attributes the server works out (health, status, shell, operating system, uri) are left
// unknown on change because the server may change them.
func GetDeploymentTargetResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"environments": resourceSchema.ListAttribute{
			Description: "A list of environment IDs associated with this resource.",
			ElementType: types.StringType,
			Required:    true,
			Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
		},
		"has_latest_calamari": resourceSchema.BoolAttribute{
			Computed: true,
		},
		"health_status": GetDeploymentTargetHealthStatusResourceSchema(),
		"id":            GetIdResourceSchema(),
		"is_disabled": resourceSchema.BoolAttribute{
			Computed:      true,
			Optional:      true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		},
		"is_in_process": resourceSchema.BoolAttribute{
			Computed: true,
		},
		"machine_policy_id": resourceSchema.StringAttribute{
			Computed:      true,
			Optional:      true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"name": GetNameResourceSchema(true),
		"operating_system": resourceSchema.StringAttribute{
			Computed: true,
			Optional: true,
		},
		"roles": resourceSchema.ListAttribute{
			ElementType: types.StringType,
			Required:    true,
			Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
		},
		"shell_name": resourceSchema.StringAttribute{
			Computed: true,
			Optional: true,
		},
		"shell_version": resourceSchema.StringAttribute{
			Computed: true,
			Optional: true,
		},
		"space_id":                          GetDeploymentTargetSpaceIdResourceSchema(),
		"status":                            GetDeploymentTargetStatusResourceSchema(),
		"status_summary":                    GetDeploymentTargetStatusSummaryResourceSchema(),
		"tenanted_deployment_participation": GetDeploymentTargetTenantedDeploymentParticipationResourceSchema(),
		"tenants":                           GetDeploymentTargetTenantsResourceSchema(),
		"tenant_tags":                       GetDeploymentTargetTenantTagsResourceSchema(),
		"thumbprint": resourceSchema.StringAttribute{
			Computed:      true,
			Optional:      true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"uri": resourceSchema.StringAttribute{
			Computed: true,
			Optional: true,
		},
	}
}

func GetDeploymentTargetHealthStatusResourceSchema() resourceSchema.StringAttribute {
	return resourceSchema.StringAttribute{
		Computed:    true,
		Description: "Represents the health status of this deployment target. Valid health statuses are `HasWarnings`, `Healthy`, `Unavailable`, `Unhealthy`, or `Unknown`.",
		Optional:    true,
		Validators: []validator.String{
			stringvalidator.OneOf("HasWarnings", "Healthy", "Unavailable", "Unhealthy", "Unknown"),
		},
	}
}

func GetDeploymentTargetSpaceIdResourceSchema() resourceSchema.StringAttribute {
	return resourceSchema.StringAttribute{
		Computed:    true,
		Description: "The space ID associated with this resource.",
		Optional:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
			stringplanmodifier.RequiresReplace(),
		},
	}
}

func GetDeploymentTargetStatusResourceSchema() resourceSchema.StringAttribute {
	return resourceSchema.StringAttribute{
		Computed:    true,
		Description: "The status of this resource. Valid statuses are `CalamariNeedsUpgrade`, `Disabled`, `NeedsUpgrade`, `Offline`, `Online`, or `Unknown`.",
		Optional:    true,
		Validators: []validator.String{
			stringvalidator.OneOf("CalamariNeedsUpgrade", "Disabled", "NeedsUpgrade", "Offline", "Online", "Unknown"),
		},
	}
}

func GetDeploymentTargetStatusSummaryResourceSchema() resourceSchema.StringAttribute {
	return resourceSchema.StringAttribute{
		Computed:    true,
		Description: "A summary elaborating on the status of this resource.",
		Optional:    true,
	}
}

func GetDeploymentTargetTenantedDeploymentParticipationResourceSchema() resourceSchema.StringAttribute {
	return resourceSchema.StringAttribute{
		Computed:      true,
		Description:   "The tenanted deployment mode of the resource. Valid account types are `Untenanted`, `TenantedOrUntenanted`, or `Tenanted`.",
		Optional:      true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		Validators: []validator.String{
			stringvalidator.OneOf("Untenanted", "TenantedOrUntenanted", "Tenanted"),
		},
	}
}

func GetDeploymentTargetTenantsResourceSchema() resourceSchema.ListAttribute {
	return resourceSchema.ListAttribute{
		Computed:      true,
		Description:   "A list of tenant IDs associated with this resource.",
		ElementType:   types.StringType,
		Optional:      true,
		PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
	}
}

func GetDeploymentTargetTenantTagsResourceSchema() resourceSchema.ListAttribute {
	return resourceSchema.ListAttribute{
		Computed:      true,
		Description:   "A list of tenant tags associated with this resource.",
		ElementType:   types.StringType,
		Optional:      true,
		PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
	}
}

// ExpandDeploymentTarget builds the API deployment target from the shared attributes and the type's endpoint.
func ExpandDeploymentTarget(model DeploymentTargetModel, endpoint machines.IEndpoint) *machines.DeploymentTarget {
	deploymentTarget := machines.NewDeploymentTarget(
		model.Name.ValueString(),
		endpoint,
		util.ExpandStringList(model.Environments),
		util.ExpandStringList(model.Roles),
	)
	deploymentTarget.ID = model.ID.ValueString()
	deploymentTarget.TenantedDeploymentMode = core.TenantedDeploymentMode(model.TenantedDeploymentParticipation.ValueString())
	deploymentTarget.TenantIDs = expandStringListOrEmpty(model.Tenants)
	deploymentTarget.TenantTags = expandStringListOrEmpty(model.TenantTags)
	deploymentTarget.MachinePolicyID = model.MachinePolicyID.ValueString()
	deploymentTarget.IsDisabled = model.IsDisabled.ValueBool()
	deploymentTarget.Thumbprint = model.Thumbprint.ValueString()
	deploymentTarget.URI = model.URI.ValueString()
	deploymentTarget.SpaceID = model.SpaceID.ValueString()
	return deploymentTarget
}

func expandStringListOrEmpty(list types.List) []string {
	values := util.ExpandStringList(list)
	if values == nil {
		return []string{}
	}
	return values
}

// FlattenDeploymentTarget writes the shared attributes of an API deployment target into a resource model.
//
// After create or update (refresh false) the model holds the plan, and every known planned value is kept: Terraform
// requires the result to match the plan, and the server does not echo every value (it sorts roles, and ignores some
// values for some target types). Only values left unknown in the plan come from the API. On read (refresh true) the
// model holds the prior state and every value comes from the API, with lists keeping their order when the server
// returns the same values in a different order.
func FlattenDeploymentTarget(model *DeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) {
	model.ID = types.StringValue(deploymentTarget.GetID())
	model.Environments = ValueAfterApply(refresh, model.Environments, util.StringListKeepingOrder(model.Environments, deploymentTarget.EnvironmentIDs))
	model.HasLatestCalamari = ValueAfterApply(refresh, model.HasLatestCalamari, types.BoolValue(deploymentTarget.HasLatestCalamari))
	model.HealthStatus = ValueAfterApply(refresh, model.HealthStatus, types.StringValue(deploymentTarget.HealthStatus))
	model.IsDisabled = ValueAfterApply(refresh, model.IsDisabled, types.BoolValue(deploymentTarget.IsDisabled))
	model.IsInProcess = ValueAfterApply(refresh, model.IsInProcess, types.BoolValue(deploymentTarget.IsInProcess))
	model.MachinePolicyID = ValueAfterApply(refresh, model.MachinePolicyID, types.StringValue(deploymentTarget.MachinePolicyID))
	model.Name = ValueAfterApply(refresh, model.Name, types.StringValue(deploymentTarget.Name))
	model.OperatingSystem = ValueAfterApply(refresh, model.OperatingSystem, types.StringValue(deploymentTarget.OperatingSystem))
	model.Roles = ValueAfterApply(refresh, model.Roles, util.StringListKeepingOrder(model.Roles, deploymentTarget.Roles))
	model.ShellName = ValueAfterApply(refresh, model.ShellName, types.StringValue(deploymentTarget.ShellName))
	model.ShellVersion = ValueAfterApply(refresh, model.ShellVersion, types.StringValue(deploymentTarget.ShellVersion))
	model.SpaceID = ValueAfterApply(refresh, model.SpaceID, types.StringValue(deploymentTarget.SpaceID))
	model.Status = ValueAfterApply(refresh, model.Status, types.StringValue(deploymentTarget.Status))
	model.StatusSummary = ValueAfterApply(refresh, model.StatusSummary, types.StringValue(deploymentTarget.StatusSummary))
	model.TenantedDeploymentParticipation = ValueAfterApply(refresh, model.TenantedDeploymentParticipation, types.StringValue(string(deploymentTarget.TenantedDeploymentMode)))
	model.Tenants = ValueAfterApply(refresh, model.Tenants, util.StringListKeepingOrder(model.Tenants, deploymentTarget.TenantIDs))
	model.TenantTags = ValueAfterApply(refresh, model.TenantTags, util.StringListKeepingOrder(model.TenantTags, deploymentTarget.TenantTags))
	model.Thumbprint = ValueAfterApply(refresh, model.Thumbprint, types.StringValue(deploymentTarget.Thumbprint))
	model.URI = ValueAfterApply(refresh, model.URI, types.StringValue(deploymentTarget.URI))
}

// ValueAfterApply returns the value to store for an attribute: after create or update (refresh false) a known planned
// value is kept, otherwise the value from the API is used.
func ValueAfterApply[T attr.Value](refresh bool, planned T, fromAPI T) T {
	if !refresh && !planned.IsUnknown() {
		return planned
	}
	return fromAPI
}

// TentacleURLValue maps the API URI of a Tentacle endpoint onto a tentacle_url attribute. Octopus Server stores the
// URI with a lowercase host, so a value that only differs in casing keeps the prior (configured) value.
func TentacleURLValue(prior types.String, uri *url.URL) types.String {
	value := ""
	if uri != nil {
		value = uri.String()
	}
	if !prior.IsNull() && !prior.IsUnknown() && strings.EqualFold(prior.ValueString(), value) {
		return prior
	}
	return types.StringValue(value)
}

// IsImportedDeploymentTarget reports whether a model read from state comes from an import. An import only sets the
// ID, so the required name is still null.
func IsImportedDeploymentTarget(model DeploymentTargetModel) bool {
	return model.Name.IsNull()
}

// GetDeploymentTargetElementAttributeTypes returns the object attribute types of one item in a deployment target
// data source list, for the attributes every deployment target has. In the SDK each data source item used its
// resource schema with every attribute made computed.
func GetDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"environments":                      types.ListType{ElemType: types.StringType},
		"has_latest_calamari":               types.BoolType,
		"health_status":                     types.StringType,
		"id":                                types.StringType,
		"is_disabled":                       types.BoolType,
		"is_in_process":                     types.BoolType,
		"machine_policy_id":                 types.StringType,
		"name":                              types.StringType,
		"operating_system":                  types.StringType,
		"roles":                             types.ListType{ElemType: types.StringType},
		"shell_name":                        types.StringType,
		"shell_version":                     types.StringType,
		"space_id":                          types.StringType,
		"status":                            types.StringType,
		"status_summary":                    types.StringType,
		"tenanted_deployment_participation": types.StringType,
		"tenants":                           types.ListType{ElemType: types.StringType},
		"tenant_tags":                       types.ListType{ElemType: types.StringType},
		"thumbprint":                        types.StringType,
		"uri":                               types.StringType,
	}
}

// FlattenDeploymentTargetElement returns the values of the attributes every deployment target has, for one item of
// a deployment target data source list. Like the SDK, empty values are zero values rather than null.
func FlattenDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) map[string]attr.Value {
	return map[string]attr.Value{
		"environments":                      util.FlattenStringList(deploymentTarget.EnvironmentIDs),
		"has_latest_calamari":               types.BoolValue(deploymentTarget.HasLatestCalamari),
		"health_status":                     types.StringValue(deploymentTarget.HealthStatus),
		"id":                                types.StringValue(deploymentTarget.GetID()),
		"is_disabled":                       types.BoolValue(deploymentTarget.IsDisabled),
		"is_in_process":                     types.BoolValue(deploymentTarget.IsInProcess),
		"machine_policy_id":                 types.StringValue(deploymentTarget.MachinePolicyID),
		"name":                              types.StringValue(deploymentTarget.Name),
		"operating_system":                  types.StringValue(deploymentTarget.OperatingSystem),
		"roles":                             util.FlattenStringList(deploymentTarget.Roles),
		"shell_name":                        types.StringValue(deploymentTarget.ShellName),
		"shell_version":                     types.StringValue(deploymentTarget.ShellVersion),
		"space_id":                          types.StringValue(deploymentTarget.SpaceID),
		"status":                            types.StringValue(deploymentTarget.Status),
		"status_summary":                    types.StringValue(deploymentTarget.StatusSummary),
		"tenanted_deployment_participation": types.StringValue(string(deploymentTarget.TenantedDeploymentMode)),
		"tenants":                           util.FlattenStringList(deploymentTarget.TenantIDs),
		"tenant_tags":                       util.FlattenStringList(deploymentTarget.TenantTags),
		"thumbprint":                        types.StringValue(deploymentTarget.Thumbprint),
		"uri":                               types.StringValue(deploymentTarget.URI),
	}
}

// NewDeploymentTargetElement builds one data source list item from the shared values and the type's own values.
// Values whose names are not in attributeTypes are dropped, as the SDK's keepDataSchemaKeys did.
func NewDeploymentTargetElement(attributeTypes map[string]attr.Type, values ...map[string]attr.Value) (types.Object, diag.Diagnostics) {
	merged := map[string]attr.Value{}
	for _, v := range values {
		for name, value := range v {
			if _, ok := attributeTypes[name]; ok {
				merged[name] = value
			}
		}
	}
	return types.ObjectValue(attributeTypes, merged)
}

// mergeAttributeTypes returns one map holding the entries of every given map.
func mergeAttributeTypes(maps ...map[string]attr.Type) map[string]attr.Type {
	merged := map[string]attr.Type{}
	for _, m := range maps {
		for name, attributeType := range m {
			merged[name] = attributeType
		}
	}
	return merged
}
