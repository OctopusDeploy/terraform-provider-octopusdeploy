package schemas

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const MachinePolicyResourceName = "machine_policy"
const MachinePoliciesDataSourceName = "machine_policies"

type MachinePolicySchema struct{}

var _ EntitySchema = MachinePolicySchema{}

type MachinePolicyResourceModel struct {
	ConnectionConnectTimeout           types.Int64  `tfsdk:"connection_connect_timeout"`
	ConnectionRetryCountLimit          types.Int64  `tfsdk:"connection_retry_count_limit"`
	ConnectionRetrySleepInterval       types.Int64  `tfsdk:"connection_retry_sleep_interval"`
	ConnectionRetryTimeLimit           types.Int64  `tfsdk:"connection_retry_time_limit"`
	Description                        types.String `tfsdk:"description"`
	IsDefault                          types.Bool   `tfsdk:"is_default"`
	MachineCleanupPolicy               types.Set    `tfsdk:"machine_cleanup_policy"`
	MachineConnectivityPolicy          types.Set    `tfsdk:"machine_connectivity_policy"`
	MachineHealthCheckPolicy           types.Set    `tfsdk:"machine_health_check_policy"`
	MachineUpdatePolicy                types.Set    `tfsdk:"machine_update_policy"`
	MachinePackageCacheRetentionPolicy types.Set    `tfsdk:"machine_package_cache_retention_policy"`
	Name                               types.String `tfsdk:"name"`
	PollingRequestQueueTimeout         types.Int64  `tfsdk:"polling_request_queue_timeout"`
	SpaceID                            types.String `tfsdk:"space_id"`

	ResourceModel
}

type MachinePoliciesDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	IDs             types.List   `tfsdk:"ids"`
	MachinePolicies types.List   `tfsdk:"machine_policies"`
	PartialName     types.String `tfsdk:"partial_name"`
	Skip            types.Int64  `tfsdk:"skip"`
	SpaceID         types.String `tfsdk:"space_id"`
	Take            types.Int64  `tfsdk:"take"`
}

func (m MachinePolicySchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages machine policies in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"connection_connect_timeout": resourceSchema.Int64Attribute{
				Description: "In nanoseconds. Minimum value: 10000000000 (10 seconds).",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(int64(time.Minute)),
			},
			"connection_retry_count_limit": resourceSchema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(5),
			},
			"connection_retry_sleep_interval": resourceSchema.Int64Attribute{
				Description: "In nanoseconds.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(int64(time.Second)),
			},
			"connection_retry_time_limit": resourceSchema.Int64Attribute{
				Description: "In nanoseconds. Minimum value: 10000000000 (10 seconds). Maximum value: 1800000000000 (30 minutes).",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(int64(5 * time.Minute)),
			},
			"description": GetDescriptionResourceSchema("machine policy"),
			"id":          GetIdResourceSchema(),
			"is_default": resourceSchema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"name": GetNameResourceSchema(true),
			"polling_request_queue_timeout": resourceSchema.Int64Attribute{
				Description: "In nanoseconds. Minimum value: 10000000000 (10 seconds). Maximum value: 1800000000000 (30 minutes).",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(int64(2 * time.Minute)),
			},
			"space_id": resourceSchema.StringAttribute{
				Description: "The space ID associated with this resource.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]resourceSchema.Block{
			"machine_cleanup_policy":                 machinePolicySetBlock(getMachineCleanupPolicyResourceAttributes(), nil, machineCleanupPolicyBlockDefaults()),
			"machine_connectivity_policy":            machinePolicySetBlock(getMachineConnectivityPolicyResourceAttributes(), nil, machineConnectivityPolicyBlockDefaults()),
			"machine_health_check_policy":            machinePolicySetBlock(getMachineHealthCheckPolicyResourceAttributes(), getMachineHealthCheckPolicyResourceBlocks(), machineHealthCheckPolicyBlockDefaults()),
			"machine_package_cache_retention_policy": machinePolicySetBlock(getMachinePackageCacheRetentionPolicyResourceAttributes(), nil, machinePackageCacheRetentionPolicyBlockDefaults()),
			"machine_update_policy":                  machinePolicySetBlock(getMachineUpdatePolicyResourceAttributes(), nil, machineUpdatePolicyBlockDefaults()),
		},
	}
}

// machinePolicySetBlock builds one of the policy blocks. The SDK marked these blocks optional and computed, and gave
// attributes inside them defaults. The Framework cannot express either on a block, and it applies attribute defaults
// inside set blocks incorrectly, so the block's plan modifier does both.
func machinePolicySetBlock(attributes map[string]resourceSchema.Attribute, blocks map[string]resourceSchema.Block, defaults machinePolicyBlockDefaults) resourceSchema.SetNestedBlock {
	return resourceSchema.SetNestedBlock{
		NestedObject: resourceSchema.NestedBlockObject{
			Attributes: attributes,
			Blocks:     blocks,
		},
		PlanModifiers: []planmodifier.Set{
			defaults,
		},
		Validators: []validator.Set{
			setvalidator.SizeAtMost(1),
		},
	}
}

// machinePolicyBlockDefaults plans one policy block the way the SDK did:
//   - a block left out of the configuration keeps the value in state, or, on create, plans the policy the client
//     sends by default (DefaultElement), which is what the server then returns;
//   - an attribute left out of a configured block plans its SDK default, or the zero value the SDK stored for it
//     (AttributeDefaults);
//   - a computed attribute left out of a configured block keeps its value in state (ComputedAttributes);
//   - attributes left out of nested list blocks plan their SDK defaults or zero values (ListBlockDefaults).
//
// Terraform trusts the provider's plan for set blocks, so planning values the configuration leaves out is accepted.
type machinePolicyBlockDefaults struct {
	AttributeTypes     map[string]attr.Type
	DefaultElement     map[string]attr.Value
	AttributeDefaults  map[string]attr.Value
	ComputedAttributes []string
	ListBlockDefaults  map[string]map[string]attr.Value
	Adjust             func(config map[string]attr.Value, planned map[string]attr.Value)
}

func (m machinePolicyBlockDefaults) Description(_ context.Context) string {
	return "Plans the SDK defaults for a machine policy block."
}

func (m machinePolicyBlockDefaults) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m machinePolicyBlockDefaults) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if req.ConfigValue.IsUnknown() {
		return
	}

	objectType := types.ObjectType{AttrTypes: m.AttributeTypes}

	var stateElement map[string]attr.Value
	if !req.StateValue.IsNull() && !req.StateValue.IsUnknown() && len(req.StateValue.Elements()) > 0 {
		if object, ok := req.StateValue.Elements()[0].(types.Object); ok {
			stateElement = object.Attributes()
		}
	}

	if req.ConfigValue.IsNull() || len(req.ConfigValue.Elements()) == 0 {
		if stateElement != nil {
			resp.PlanValue = req.StateValue
			return
		}

		planned, diags := types.SetValue(objectType, []attr.Value{types.ObjectValueMust(m.AttributeTypes, m.DefaultElement)})
		resp.Diagnostics.Append(diags...)
		if !diags.HasError() {
			resp.PlanValue = planned
		}
		return
	}

	configObject, ok := req.ConfigValue.Elements()[0].(types.Object)
	if !ok || configObject.IsNull() || configObject.IsUnknown() {
		return
	}

	config := configObject.Attributes()
	planned := make(map[string]attr.Value, len(config))
	for name, value := range config {
		planned[name] = value
	}

	for name, value := range m.AttributeDefaults {
		if planned[name].IsNull() {
			planned[name] = value
		}
	}

	for _, name := range m.ComputedAttributes {
		if !planned[name].IsNull() {
			continue
		}
		if stateElement != nil {
			planned[name] = stateElement[name]
		} else {
			planned[name] = unknownValue(ctx, m.AttributeTypes[name])
		}
	}

	for name, defaults := range m.ListBlockDefaults {
		list, ok := planned[name].(types.List)
		if !ok || list.IsNull() || list.IsUnknown() {
			continue
		}

		elementType := list.ElementType(ctx).(types.ObjectType)
		elements := make([]attr.Value, 0, len(list.Elements()))
		for _, element := range list.Elements() {
			object, ok := element.(types.Object)
			if !ok || object.IsNull() || object.IsUnknown() {
				elements = append(elements, element)
				continue
			}

			attributes := make(map[string]attr.Value, len(object.Attributes()))
			for k, v := range object.Attributes() {
				attributes[k] = v
			}
			for k, v := range defaults {
				if attributes[k].IsNull() {
					attributes[k] = v
				}
			}
			elements = append(elements, types.ObjectValueMust(elementType.AttrTypes, attributes))
		}
		planned[name] = types.ListValueMust(elementType, elements)
	}

	if m.Adjust != nil {
		m.Adjust(config, planned)
	}

	plannedObject, diags := types.ObjectValue(m.AttributeTypes, planned)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}

	plannedSet, diags := types.SetValue(objectType, []attr.Value{plannedObject})
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() {
		resp.PlanValue = plannedSet
	}
}

func unknownValue(ctx context.Context, t attr.Type) attr.Value {
	switch t {
	case types.Int64Type:
		return types.Int64Unknown()
	case types.StringType:
		return types.StringUnknown()
	case types.BoolType:
		return types.BoolUnknown()
	}
	value, _ := t.ValueFromTerraform(ctx, tftypes.NewValue(t.TerraformType(ctx), tftypes.UnknownValue))
	return value
}

func machineScriptPolicyAttributeDefaults() map[string]attr.Value {
	return map[string]attr.Value{
		"run_type":    types.StringValue("InheritFromDefault"),
		"script_body": types.StringValue(""),
	}
}

func machineScriptPolicyDefaultList() types.List {
	return types.ListValueMust(types.ObjectType{AttrTypes: MachineScriptPolicyObjectType()}, []attr.Value{
		types.ObjectValueMust(MachineScriptPolicyObjectType(), machineScriptPolicyAttributeDefaults()),
	})
}

// The DefaultElement values below are the policies machinepolicies.NewMachinePolicy sends, as the resource reads them
// back. TestMachinePolicyBlockDefaultsMatchTheClient keeps them in step with the client.

func machineCleanupPolicyBlockDefaults() machinePolicyBlockDefaults {
	return machinePolicyBlockDefaults{
		AttributeTypes: MachineCleanupPolicyObjectType(),
		DefaultElement: map[string]attr.Value{
			"delete_machines_behavior":         types.StringValue("DoNotDelete"),
			"delete_machines_elapsed_timespan": types.Int64Value(int64(time.Hour)),
		},
		AttributeDefaults: map[string]attr.Value{
			"delete_machines_behavior": types.StringValue("DoNotDelete"),
		},
		ComputedAttributes: []string{"delete_machines_elapsed_timespan"},
	}
}

func machineConnectivityPolicyBlockDefaults() machinePolicyBlockDefaults {
	return machinePolicyBlockDefaults{
		AttributeTypes: MachineConnectivityPolicyObjectType(),
		DefaultElement: map[string]attr.Value{
			"machine_connectivity_behavior": types.StringValue("ExpectedToBeOnline"),
		},
		AttributeDefaults: map[string]attr.Value{
			"machine_connectivity_behavior": types.StringValue("ExpectedToBeOnline"),
		},
	}
}

func machineHealthCheckPolicyBlockDefaults() machinePolicyBlockDefaults {
	return machinePolicyBlockDefaults{
		AttributeTypes: MachineHealthCheckPolicyObjectType(),
		DefaultElement: map[string]attr.Value{
			"bash_health_check_policy":       machineScriptPolicyDefaultList(),
			"health_check_cron":              types.StringValue(""),
			"health_check_cron_timezone":     types.StringValue("UTC"),
			"health_check_interval":          types.Int64Value(int64(24 * time.Hour)),
			"health_check_type":              types.StringValue("RunScript"),
			"powershell_health_check_policy": machineScriptPolicyDefaultList(),
		},
		AttributeDefaults: map[string]attr.Value{
			"health_check_cron":          types.StringValue(""),
			"health_check_cron_timezone": types.StringValue("UTC"),
			"health_check_interval":      types.Int64Value(int64(24 * time.Hour)),
			"health_check_type":          types.StringValue("RunScript"),
		},
		ListBlockDefaults: map[string]map[string]attr.Value{
			"bash_health_check_policy":       machineScriptPolicyAttributeDefaults(),
			"powershell_health_check_policy": machineScriptPolicyAttributeDefaults(),
		},
		Adjust: func(config map[string]attr.Value, planned map[string]attr.Value) {
			// A cron schedule is sent without an interval, and the server then reports an interval of zero.
			cron, _ := config["health_check_cron"].(types.String)
			if !cron.IsNull() && cron.ValueString() != "" && config["health_check_interval"].IsNull() {
				planned["health_check_interval"] = types.Int64Value(0)
			}
		},
	}
}

func machinePackageCacheRetentionPolicyBlockDefaults() machinePolicyBlockDefaults {
	return machinePolicyBlockDefaults{
		AttributeTypes: MachinePackageCacheRetentionPolicyObjectType(),
		DefaultElement: map[string]attr.Value{
			"strategy":                     types.StringValue("Default"),
			"quantity_of_packages_to_keep": types.Int64Value(0),
			"package_unit":                 types.StringValue(""),
			"quantity_of_versions_to_keep": types.Int64Value(0),
			"version_unit":                 types.StringValue(""),
		},
		AttributeDefaults: map[string]attr.Value{
			"quantity_of_packages_to_keep": types.Int64Value(0),
			"package_unit":                 types.StringValue(""),
			"quantity_of_versions_to_keep": types.Int64Value(0),
			"version_unit":                 types.StringValue(""),
		},
	}
}

func machineUpdatePolicyBlockDefaults() machinePolicyBlockDefaults {
	return machinePolicyBlockDefaults{
		AttributeTypes: MachineUpdatePolicyObjectType(),
		DefaultElement: map[string]attr.Value{
			"calamari_update_behavior":         types.StringValue("UpdateOnDeployment"),
			"tentacle_update_account_id":       types.StringValue(""),
			"tentacle_update_behavior":         types.StringValue("NeverUpdate"),
			"kubernetes_agent_update_behavior": types.StringValue("Update"),
		},
		AttributeDefaults: map[string]attr.Value{
			"calamari_update_behavior":         types.StringValue("UpdateOnDeployment"),
			"tentacle_update_account_id":       types.StringValue(""),
			"tentacle_update_behavior":         types.StringValue("NeverUpdate"),
			"kubernetes_agent_update_behavior": types.StringValue("Update"),
		},
	}
}

// MachinePolicyBlockDefaultElements returns the policies planned for blocks left out on create, keyed by block name.
func MachinePolicyBlockDefaultElements() map[string]map[string]attr.Value {
	return map[string]map[string]attr.Value{
		"machine_cleanup_policy":                 machineCleanupPolicyBlockDefaults().DefaultElement,
		"machine_connectivity_policy":            machineConnectivityPolicyBlockDefaults().DefaultElement,
		"machine_health_check_policy":            machineHealthCheckPolicyBlockDefaults().DefaultElement,
		"machine_package_cache_retention_policy": machinePackageCacheRetentionPolicyBlockDefaults().DefaultElement,
		"machine_update_policy":                  machineUpdatePolicyBlockDefaults().DefaultElement,
	}
}

func getMachineCleanupPolicyResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"delete_machines_behavior": resourceSchema.StringAttribute{
			Optional: true,
			Computed: true,
			Validators: []validator.String{
				stringvalidator.OneOf("DeleteUnavailableMachines", "DoNotDelete"),
			},
		},
		"delete_machines_elapsed_timespan": resourceSchema.Int64Attribute{
			Description: "In nanoseconds.",
			Optional:    true,
			Computed:    true,
		},
	}
}

func getMachineConnectivityPolicyResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"machine_connectivity_behavior": resourceSchema.StringAttribute{
			Optional: true,
			Computed: true,
			Validators: []validator.String{
				stringvalidator.OneOf("ExpectedToBeOnline", "MayBeOfflineAndCanBeSkipped"),
			},
		},
	}
}

func getMachineHealthCheckPolicyResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"health_check_cron": resourceSchema.StringAttribute{
			Optional: true,
			Computed: true,
		},
		"health_check_cron_timezone": resourceSchema.StringAttribute{
			Optional: true,
			Computed: true,
		},
		"health_check_interval": resourceSchema.Int64Attribute{
			Description: "In nanoseconds. Set to 0 to perform no automatic health checks. Ignored when health_check_cron is set.",
			Optional:    true,
			Computed:    true,
		},
		"health_check_type": resourceSchema.StringAttribute{
			Optional: true,
			Computed: true,
			Validators: []validator.String{
				stringvalidator.OneOf("OnlyConnectivity", "RunScript"),
			},
		},
	}
}

func getMachineHealthCheckPolicyResourceBlocks() map[string]resourceSchema.Block {
	return map[string]resourceSchema.Block{
		"bash_health_check_policy":       getMachineScriptPolicyResourceBlock(),
		"powershell_health_check_policy": getMachineScriptPolicyResourceBlock(),
	}
}

func getMachineScriptPolicyResourceBlock() resourceSchema.ListNestedBlock {
	return resourceSchema.ListNestedBlock{
		NestedObject: resourceSchema.NestedBlockObject{
			Attributes: map[string]resourceSchema.Attribute{
				"run_type": resourceSchema.StringAttribute{
					Optional: true,
					Computed: true,
					Validators: []validator.String{
						stringvalidator.OneOf("InheritFromDefault", "Inline", "OnlyConnectivity"),
					},
				},
				"script_body": resourceSchema.StringAttribute{
					Optional: true,
					Computed: true,
				},
			},
		},
		Validators: []validator.List{
			listvalidator.IsRequired(),
			listvalidator.SizeBetween(1, 1),
		},
	}
}

func getMachinePackageCacheRetentionPolicyResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"strategy": resourceSchema.StringAttribute{
			Description: "The behaviour of the cache retention policy. Valid values are `Default` (let Octopus decide), `Quantities` (keep by a specified number of packages and versions).",
			Required:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("Default", "Quantities"),
			},
		},
		"quantity_of_packages_to_keep": resourceSchema.Int64Attribute{
			Description: "The number of packages to keep.",
			Optional:    true,
			Computed:    true,
		},
		"package_unit": resourceSchema.StringAttribute{
			Description: "The method of counting packages when applying the Quantities strategy.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("Items"),
			},
		},
		"quantity_of_versions_to_keep": resourceSchema.Int64Attribute{
			Description: "The number of package versions to keep.",
			Optional:    true,
			Computed:    true,
		},
		"version_unit": resourceSchema.StringAttribute{
			Description: "The method of counting package versions when applying the Quantities strategy.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("Items"),
			},
		},
	}
}

func getMachineUpdatePolicyResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"calamari_update_behavior": resourceSchema.StringAttribute{
			Description: "The behaviour of how Calamari is updated. Valid values are `UpdateAlways`, `UpdateOnDeployment` and `UpdateOnNewMachine`.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("UpdateAlways", "UpdateOnDeployment", "UpdateOnNewMachine"),
			},
		},
		"tentacle_update_account_id": resourceSchema.StringAttribute{
			Description: "The Account ID to perform any Tentacle updates under.",
			Optional:    true,
			Computed:    true,
		},
		"tentacle_update_behavior": resourceSchema.StringAttribute{
			Description: "The behaviour of how Tentacle machines are updated. Valid values are `NeverUpdate` and `Update`.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("NeverUpdate", "Update"),
			},
		},
		"kubernetes_agent_update_behavior": resourceSchema.StringAttribute{
			Description: "The behaviour of how Kubernetes agent machines are updated. Valid values are `NeverUpdate`, `Update` and `Block`.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("NeverUpdate", "Update", "Block"),
			},
		},
	}
}

func (m MachinePolicySchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing machine policies.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id": datasourceSchema.StringAttribute{
				Description: "The ID of this resource.",
				Computed:    true,
			},
			"ids": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of IDs.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"machine_policies": datasourceSchema.ListAttribute{
				Description: "A list of machine policies that match the filter(s).",
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: MachinePolicyObjectType()},
			},
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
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
		},
	}
}

func MachineScriptPolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"run_type":    types.StringType,
		"script_body": types.StringType,
	}
}

func MachineCleanupPolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"delete_machines_behavior":         types.StringType,
		"delete_machines_elapsed_timespan": types.Int64Type,
	}
}

func MachineConnectivityPolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"machine_connectivity_behavior": types.StringType,
	}
}

func MachineHealthCheckPolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"bash_health_check_policy":       types.ListType{ElemType: types.ObjectType{AttrTypes: MachineScriptPolicyObjectType()}},
		"health_check_cron":              types.StringType,
		"health_check_cron_timezone":     types.StringType,
		"health_check_interval":          types.Int64Type,
		"health_check_type":              types.StringType,
		"powershell_health_check_policy": types.ListType{ElemType: types.ObjectType{AttrTypes: MachineScriptPolicyObjectType()}},
	}
}

func MachinePackageCacheRetentionPolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"strategy":                     types.StringType,
		"quantity_of_packages_to_keep": types.Int64Type,
		"package_unit":                 types.StringType,
		"quantity_of_versions_to_keep": types.Int64Type,
		"version_unit":                 types.StringType,
	}
}

func MachineUpdatePolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"calamari_update_behavior":         types.StringType,
		"tentacle_update_account_id":       types.StringType,
		"tentacle_update_behavior":         types.StringType,
		"kubernetes_agent_update_behavior": types.StringType,
	}
}

func MachinePolicyObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"connection_connect_timeout":             types.Int64Type,
		"connection_retry_count_limit":           types.Int64Type,
		"connection_retry_sleep_interval":        types.Int64Type,
		"connection_retry_time_limit":            types.Int64Type,
		"description":                            types.StringType,
		"id":                                     types.StringType,
		"is_default":                             types.BoolType,
		"machine_cleanup_policy":                 types.SetType{ElemType: types.ObjectType{AttrTypes: MachineCleanupPolicyObjectType()}},
		"machine_connectivity_policy":            types.SetType{ElemType: types.ObjectType{AttrTypes: MachineConnectivityPolicyObjectType()}},
		"machine_health_check_policy":            types.SetType{ElemType: types.ObjectType{AttrTypes: MachineHealthCheckPolicyObjectType()}},
		"machine_update_policy":                  types.SetType{ElemType: types.ObjectType{AttrTypes: MachineUpdatePolicyObjectType()}},
		"machine_package_cache_retention_policy": types.SetType{ElemType: types.ObjectType{AttrTypes: MachinePackageCacheRetentionPolicyObjectType()}},
		"name":                                   types.StringType,
		"polling_request_queue_timeout":          types.Int64Type,
		"space_id":                               types.StringType,
	}
}
