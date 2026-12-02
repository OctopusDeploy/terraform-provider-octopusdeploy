package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machinepolicies"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type machinePolicyResource struct {
	*Config
}

func NewMachinePolicyResource() resource.Resource {
	return &machinePolicyResource{}
}

var _ resource.ResourceWithImportState = &machinePolicyResource{}

func (r *machinePolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.MachinePolicyResourceName)
}

func (r *machinePolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.MachinePolicySchema{}.GetResourceSchema()
}

func (r *machinePolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *machinePolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *machinePolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.MachinePolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	machinePolicy := expandMachinePolicy(&plan)
	util.Create(ctx, "machine policy", machinePolicy)

	createdMachinePolicy, err := machinepolicies.Add(r.Config.Client, machinePolicy)
	if err != nil {
		resp.Diagnostics.AddError("unable to create machine policy", err.Error())
		return
	}

	state := flattenMachinePolicyResource(createdMachinePolicy)
	keepOmittedMachinePolicyBlocks(&state, &plan)

	util.Created(ctx, "machine policy", createdMachinePolicy.GetID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *machinePolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.MachinePolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, "machine policy", state.ID.ValueString())

	machinePolicy, err := machinepolicies.GetByID(r.Config.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, &state, err, "machine policy"); err != nil {
			resp.Diagnostics.AddError("unable to load machine policy", err.Error())
		}
		return
	}

	newState := flattenMachinePolicyResource(machinePolicy)

	util.Read(ctx, "machine policy", machinePolicy.GetID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *machinePolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.MachinePolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	machinePolicy := expandMachinePolicy(&plan)
	machinePolicy.ID = state.ID.ValueString()
	util.Update(ctx, "machine policy", machinePolicy)

	updatedMachinePolicy, err := machinepolicies.Update(r.Config.Client, machinePolicy)
	if err != nil {
		resp.Diagnostics.AddError("unable to update machine policy", err.Error())
		return
	}

	newState := flattenMachinePolicyResource(updatedMachinePolicy)
	keepOmittedMachinePolicyBlocks(&newState, &plan)

	util.Updated(ctx, "machine policy", updatedMachinePolicy.GetID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *machinePolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.MachinePolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, "machine policy", state.ID.ValueString())

	if err := machinepolicies.DeleteByID(r.Config.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete machine policy", err.Error())
		return
	}

	util.Deleted(ctx, "machine policy", state.ID.ValueString())
}

// keepOmittedMachinePolicyBlocks keeps a policy block empty after create or update when the plan has no block, because
// Terraform requires the applied block count to match the plan. The next refresh reads the block from the server.
func keepOmittedMachinePolicyBlocks(state *schemas.MachinePolicyResourceModel, plan *schemas.MachinePolicyResourceModel) {
	keep := func(planned types.Set, actual *types.Set) {
		if planned.IsNull() || len(planned.Elements()) == 0 {
			*actual = planned
		}
	}

	keep(plan.MachineCleanupPolicy, &state.MachineCleanupPolicy)
	keep(plan.MachineConnectivityPolicy, &state.MachineConnectivityPolicy)
	keep(plan.MachineHealthCheckPolicy, &state.MachineHealthCheckPolicy)
	keep(plan.MachineUpdatePolicy, &state.MachineUpdatePolicy)
	keep(plan.MachinePackageCacheRetentionPolicy, &state.MachinePackageCacheRetentionPolicy)

	keepPlannedHealthCheckCron(state, plan)

	// The client omits an empty description, so the server keeps the old one when it is removed. Terraform requires
	// the applied value to match the plan; a later refresh reads the server's value, as the SDK did.
	if plan.Description.IsNull() {
		state.Description = plan.Description
	}
}

// keepPlannedHealthCheckCron stores the configured cron after create or update. The server rewrites some cron
// expressions (a month of 1 comes back as Jan), and Terraform requires the applied value to match the plan. A later
// refresh reads the server's form, as the SDK did.
func keepPlannedHealthCheckCron(state *schemas.MachinePolicyResourceModel, plan *schemas.MachinePolicyResourceModel) {
	planned, ok := firstSetElement(plan.MachineHealthCheckPolicy)
	if !ok {
		return
	}
	plannedCron, ok := planned["health_check_cron"].(types.String)
	if !ok || plannedCron.IsNull() || plannedCron.IsUnknown() {
		return
	}

	actual, ok := firstSetElement(state.MachineHealthCheckPolicy)
	if !ok {
		return
	}
	actualCron, _ := actual["health_check_cron"].(types.String)
	if actualCron.IsNull() || actualCron.Equal(plannedCron) {
		return
	}

	attributes := make(map[string]attr.Value, len(actual))
	for k, v := range actual {
		attributes[k] = v
	}
	attributes["health_check_cron"] = plannedCron
	state.MachineHealthCheckPolicy = singleElementSet(schemas.MachineHealthCheckPolicyObjectType(), attributes)
}

// expandMachinePolicy follows the SDK implementation: a zero value counts as not set and keeps the client default.
func expandMachinePolicy(model *schemas.MachinePolicyResourceModel) *machinepolicies.MachinePolicy {
	machinePolicy := machinepolicies.NewMachinePolicy(model.Name.ValueString())
	machinePolicy.ID = model.ID.ValueString()

	if v := model.ConnectionConnectTimeout.ValueInt64(); v != 0 {
		machinePolicy.ConnectionConnectTimeout = time.Duration(v)
	}

	if v := model.ConnectionRetryCountLimit.ValueInt64(); v != 0 {
		machinePolicy.ConnectionRetryCountLimit = int32(v)
	}

	if v := model.ConnectionRetrySleepInterval.ValueInt64(); v != 0 {
		machinePolicy.ConnectionRetrySleepInterval = time.Duration(v)
	}

	if v := model.ConnectionRetryTimeLimit.ValueInt64(); v != 0 {
		machinePolicy.ConnectionRetryTimeLimit = time.Duration(v)
	}

	if v := model.Description.ValueString(); v != "" {
		machinePolicy.Description = v
	}

	if model.IsDefault.ValueBool() {
		machinePolicy.IsDefault = true
	}

	if element, ok := firstSetElement(model.MachineCleanupPolicy); ok {
		machinePolicy.MachineCleanupPolicy = expandMachineCleanupPolicy(element)
	}

	if element, ok := firstSetElement(model.MachineConnectivityPolicy); ok {
		machinePolicy.MachineConnectivityPolicy = expandMachineConnectivityPolicy(element)
	}

	if element, ok := firstSetElement(model.MachineHealthCheckPolicy); ok {
		machinePolicy.MachineHealthCheckPolicy = expandMachineHealthCheckPolicy(element)
	}

	if element, ok := firstSetElement(model.MachineUpdatePolicy); ok {
		machinePolicy.MachineUpdatePolicy = expandMachineUpdatePolicy(element)
	}

	if element, ok := firstSetElement(model.MachinePackageCacheRetentionPolicy); ok {
		machinePolicy.MachinePackageCacheRetentionPolicy = expandMachinePackageCacheRetentionPolicy(element)
	}

	if v := model.PollingRequestQueueTimeout.ValueInt64(); v != 0 {
		machinePolicy.PollingRequestQueueTimeout = time.Duration(v)
	}

	if v := model.SpaceID.ValueString(); v != "" {
		machinePolicy.SpaceID = v
	}

	return machinePolicy
}

func firstSetElement(set types.Set) (map[string]attr.Value, bool) {
	if set.IsNull() || set.IsUnknown() || len(set.Elements()) == 0 {
		return nil, false
	}

	object, ok := set.Elements()[0].(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return nil, false
	}

	return object.Attributes(), true
}

func firstListElement(list attr.Value) (map[string]attr.Value, bool) {
	l, ok := list.(types.List)
	if !ok || l.IsNull() || l.IsUnknown() || len(l.Elements()) == 0 {
		return nil, false
	}

	object, ok := l.Elements()[0].(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return nil, false
	}

	return object.Attributes(), true
}

// attrString and attrInt64 return the zero value for null or unknown values, like the SDK did.
func attrString(attributes map[string]attr.Value, name string) string {
	if v, ok := attributes[name].(types.String); ok {
		return v.ValueString()
	}
	return ""
}

func attrInt64(attributes map[string]attr.Value, name string) int64 {
	if v, ok := attributes[name].(types.Int64); ok {
		return v.ValueInt64()
	}
	return 0
}

func expandMachineCleanupPolicy(attributes map[string]attr.Value) *machinepolicies.MachineCleanupPolicy {
	machineCleanupPolicy := machinepolicies.NewMachineCleanupPolicy()
	machineCleanupPolicy.DeleteMachinesBehavior = attrString(attributes, "delete_machines_behavior")
	machineCleanupPolicy.DeleteMachinesElapsedTimeSpan = time.Duration(attrInt64(attributes, "delete_machines_elapsed_timespan"))
	return machineCleanupPolicy
}

func expandMachineConnectivityPolicy(attributes map[string]attr.Value) *machinepolicies.MachineConnectivityPolicy {
	machineConnectivityPolicy := machinepolicies.NewMachineConnectivityPolicy()
	machineConnectivityPolicy.MachineConnectivityBehavior = attrString(attributes, "machine_connectivity_behavior")
	return machineConnectivityPolicy
}

func expandMachineHealthCheckPolicy(attributes map[string]attr.Value) *machinepolicies.MachineHealthCheckPolicy {
	machineHealthCheckPolicy := machinepolicies.NewMachineHealthCheckPolicy()

	if script, ok := firstListElement(attributes["bash_health_check_policy"]); ok {
		machineHealthCheckPolicy.BashHealthCheckPolicy = expandMachineScriptPolicy(script)
	}

	if s := attrString(attributes, "health_check_cron_timezone"); s != "" {
		machineHealthCheckPolicy.HealthCheckCronTimezone = s
	}

	cron := attrString(attributes, "health_check_cron")
	interval := attrInt64(attributes, "health_check_interval")

	// The server picks the schedule from which fields are present, so send only one:
	// a cron, or an interval, or neither for no automatic health checks.
	if cron != "" {
		machineHealthCheckPolicy.HealthCheckCron = cron
		machineHealthCheckPolicy.HealthCheckInterval = 0
	} else {
		machineHealthCheckPolicy.HealthCheckCron = ""
		machineHealthCheckPolicy.HealthCheckInterval = time.Duration(interval)
	}

	machineHealthCheckPolicy.HealthCheckType = attrString(attributes, "health_check_type")

	if script, ok := firstListElement(attributes["powershell_health_check_policy"]); ok {
		machineHealthCheckPolicy.PowerShellHealthCheckPolicy = expandMachineScriptPolicy(script)
	}

	return machineHealthCheckPolicy
}

func expandMachineScriptPolicy(attributes map[string]attr.Value) *machinepolicies.MachineScriptPolicy {
	machineScriptPolicy := machinepolicies.NewMachineScriptPolicy()
	machineScriptPolicy.RunType = attrString(attributes, "run_type")
	scriptBody := attrString(attributes, "script_body")
	machineScriptPolicy.ScriptBody = &scriptBody
	return machineScriptPolicy
}

func expandMachineUpdatePolicy(attributes map[string]attr.Value) *machinepolicies.MachineUpdatePolicy {
	machineUpdatePolicy := machinepolicies.NewMachineUpdatePolicy()
	machineUpdatePolicy.CalamariUpdateBehavior = attrString(attributes, "calamari_update_behavior")
	machineUpdatePolicy.TentacleUpdateAccountID = attrString(attributes, "tentacle_update_account_id")
	machineUpdatePolicy.TentacleUpdateBehavior = attrString(attributes, "tentacle_update_behavior")
	machineUpdatePolicy.KubernetesAgentUpdateBehavior = attrString(attributes, "kubernetes_agent_update_behavior")
	return machineUpdatePolicy
}

func expandMachinePackageCacheRetentionPolicy(attributes map[string]attr.Value) *machinepolicies.MachinePackageCacheRetentionPolicy {
	machinePackageCacheRetentionPolicy := machinepolicies.NewDefaultMachinePackageCacheRetentionPolicy()

	strategy := attrString(attributes, "strategy")
	if strategy == "Default" {
		return machinePackageCacheRetentionPolicy
	}

	machinePackageCacheRetentionPolicy.Strategy = strategy
	machinePackageCacheRetentionPolicy.QuantityOfPackagesToKeep = int32(attrInt64(attributes, "quantity_of_packages_to_keep"))
	machinePackageCacheRetentionPolicy.PackageUnit = attrString(attributes, "package_unit")
	machinePackageCacheRetentionPolicy.QuantityOfVersionsToKeep = int32(attrInt64(attributes, "quantity_of_versions_to_keep"))
	machinePackageCacheRetentionPolicy.VersionUnit = attrString(attributes, "version_unit")

	return machinePackageCacheRetentionPolicy
}

// machinePolicyFlattener turns a machine policy into Terraform values. The resource stores empty optional values as
// null, because the SDK treated empty and unset alike; the data source keeps the zero values the SDK stored.
type machinePolicyFlattener struct {
	emptyAsNull bool
}

func (f machinePolicyFlattener) optionalString(s string) types.String {
	if f.emptyAsNull {
		return util.StringOrNull(s)
	}
	return types.StringValue(s)
}

func (f machinePolicyFlattener) optionalInt64(v int64) types.Int64 {
	if f.emptyAsNull && v == 0 {
		return types.Int64Null()
	}
	return types.Int64Value(v)
}

func flattenMachinePolicyResource(machinePolicy *machinepolicies.MachinePolicy) schemas.MachinePolicyResourceModel {
	f := machinePolicyFlattener{emptyAsNull: true}

	model := schemas.MachinePolicyResourceModel{
		ConnectionConnectTimeout:           types.Int64Value(int64(machinePolicy.ConnectionConnectTimeout)),
		ConnectionRetryCountLimit:          types.Int64Value(int64(machinePolicy.ConnectionRetryCountLimit)),
		ConnectionRetrySleepInterval:       types.Int64Value(int64(machinePolicy.ConnectionRetrySleepInterval)),
		ConnectionRetryTimeLimit:           types.Int64Value(int64(machinePolicy.ConnectionRetryTimeLimit)),
		Description:                        f.optionalString(machinePolicy.Description),
		IsDefault:                          types.BoolValue(machinePolicy.IsDefault),
		MachineCleanupPolicy:               f.cleanupPolicy(machinePolicy.MachineCleanupPolicy),
		MachineConnectivityPolicy:          f.connectivityPolicy(machinePolicy.MachineConnectivityPolicy),
		MachineHealthCheckPolicy:           f.healthCheckPolicy(machinePolicy.MachineHealthCheckPolicy),
		MachineUpdatePolicy:                f.updatePolicy(machinePolicy.MachineUpdatePolicy),
		MachinePackageCacheRetentionPolicy: f.packageCacheRetentionPolicy(machinePolicy.MachinePackageCacheRetentionPolicy),
		Name:                               types.StringValue(machinePolicy.Name),
		PollingRequestQueueTimeout:         types.Int64Value(int64(machinePolicy.PollingRequestQueueTimeout)),
		SpaceID:                            types.StringValue(machinePolicy.SpaceID),
	}
	model.ID = types.StringValue(machinePolicy.GetID())

	return model
}

func flattenMachinePolicyDataSource(machinePolicy *machinepolicies.MachinePolicy) attr.Value {
	f := machinePolicyFlattener{emptyAsNull: false}

	return types.ObjectValueMust(schemas.MachinePolicyObjectType(), map[string]attr.Value{
		"connection_connect_timeout":             types.Int64Value(int64(machinePolicy.ConnectionConnectTimeout)),
		"connection_retry_count_limit":           types.Int64Value(int64(machinePolicy.ConnectionRetryCountLimit)),
		"connection_retry_sleep_interval":        types.Int64Value(int64(machinePolicy.ConnectionRetrySleepInterval)),
		"connection_retry_time_limit":            types.Int64Value(int64(machinePolicy.ConnectionRetryTimeLimit)),
		"description":                            types.StringValue(machinePolicy.Description),
		"id":                                     types.StringValue(machinePolicy.GetID()),
		"is_default":                             types.BoolValue(machinePolicy.IsDefault),
		"machine_cleanup_policy":                 f.cleanupPolicy(machinePolicy.MachineCleanupPolicy),
		"machine_connectivity_policy":            f.connectivityPolicy(machinePolicy.MachineConnectivityPolicy),
		"machine_health_check_policy":            f.healthCheckPolicy(machinePolicy.MachineHealthCheckPolicy),
		"machine_update_policy":                  f.updatePolicy(machinePolicy.MachineUpdatePolicy),
		"machine_package_cache_retention_policy": f.packageCacheRetentionPolicy(machinePolicy.MachinePackageCacheRetentionPolicy),
		"name":                                   types.StringValue(machinePolicy.Name),
		"polling_request_queue_timeout":          types.Int64Value(int64(machinePolicy.PollingRequestQueueTimeout)),
		"space_id":                               types.StringValue(machinePolicy.SpaceID),
	})
}

func singleElementSet(attributeTypes map[string]attr.Type, values map[string]attr.Value) types.Set {
	objectType := types.ObjectType{AttrTypes: attributeTypes}
	if values == nil {
		return types.SetValueMust(objectType, []attr.Value{})
	}
	return types.SetValueMust(objectType, []attr.Value{types.ObjectValueMust(attributeTypes, values)})
}

func (f machinePolicyFlattener) cleanupPolicy(policy *machinepolicies.MachineCleanupPolicy) types.Set {
	if policy == nil {
		return singleElementSet(schemas.MachineCleanupPolicyObjectType(), nil)
	}

	return singleElementSet(schemas.MachineCleanupPolicyObjectType(), map[string]attr.Value{
		"delete_machines_behavior":         types.StringValue(policy.DeleteMachinesBehavior),
		"delete_machines_elapsed_timespan": types.Int64Value(int64(policy.DeleteMachinesElapsedTimeSpan)),
	})
}

func (f machinePolicyFlattener) connectivityPolicy(policy *machinepolicies.MachineConnectivityPolicy) types.Set {
	if policy == nil {
		return singleElementSet(schemas.MachineConnectivityPolicyObjectType(), nil)
	}

	return singleElementSet(schemas.MachineConnectivityPolicyObjectType(), map[string]attr.Value{
		"machine_connectivity_behavior": types.StringValue(policy.MachineConnectivityBehavior),
	})
}

func (f machinePolicyFlattener) healthCheckPolicy(policy *machinepolicies.MachineHealthCheckPolicy) types.Set {
	if policy == nil {
		return singleElementSet(schemas.MachineHealthCheckPolicyObjectType(), nil)
	}

	return singleElementSet(schemas.MachineHealthCheckPolicyObjectType(), map[string]attr.Value{
		"bash_health_check_policy":       f.scriptPolicy(policy.BashHealthCheckPolicy),
		"health_check_cron":              f.optionalString(policy.HealthCheckCron),
		"health_check_cron_timezone":     types.StringValue(policy.HealthCheckCronTimezone),
		"health_check_interval":          types.Int64Value(int64(policy.HealthCheckInterval)),
		"health_check_type":              types.StringValue(policy.HealthCheckType),
		"powershell_health_check_policy": f.scriptPolicy(policy.PowerShellHealthCheckPolicy),
	})
}

func (f machinePolicyFlattener) scriptPolicy(policy *machinepolicies.MachineScriptPolicy) types.List {
	objectType := types.ObjectType{AttrTypes: schemas.MachineScriptPolicyObjectType()}
	if policy == nil {
		return types.ListValueMust(objectType, []attr.Value{})
	}

	scriptBody := ""
	if policy.ScriptBody != nil {
		scriptBody = *policy.ScriptBody
	}

	return types.ListValueMust(objectType, []attr.Value{
		types.ObjectValueMust(schemas.MachineScriptPolicyObjectType(), map[string]attr.Value{
			"run_type":    types.StringValue(policy.RunType),
			"script_body": f.optionalString(scriptBody),
		}),
	})
}

func (f machinePolicyFlattener) updatePolicy(policy *machinepolicies.MachineUpdatePolicy) types.Set {
	if policy == nil {
		return singleElementSet(schemas.MachineUpdatePolicyObjectType(), nil)
	}

	return singleElementSet(schemas.MachineUpdatePolicyObjectType(), map[string]attr.Value{
		"calamari_update_behavior":         types.StringValue(policy.CalamariUpdateBehavior),
		"tentacle_update_account_id":       f.optionalString(policy.TentacleUpdateAccountID),
		"tentacle_update_behavior":         types.StringValue(policy.TentacleUpdateBehavior),
		"kubernetes_agent_update_behavior": types.StringValue(policy.KubernetesAgentUpdateBehavior),
	})
}

// packageCacheRetentionPolicy only reports the strategy for the Default strategy, like the SDK did.
func (f machinePolicyFlattener) packageCacheRetentionPolicy(policy *machinepolicies.MachinePackageCacheRetentionPolicy) types.Set {
	if policy == nil {
		return singleElementSet(schemas.MachinePackageCacheRetentionPolicyObjectType(), nil)
	}

	if policy.Strategy == "Default" {
		return singleElementSet(schemas.MachinePackageCacheRetentionPolicyObjectType(), map[string]attr.Value{
			"strategy":                     types.StringValue(policy.Strategy),
			"quantity_of_packages_to_keep": f.optionalInt64(0),
			"package_unit":                 f.optionalString(""),
			"quantity_of_versions_to_keep": f.optionalInt64(0),
			"version_unit":                 f.optionalString(""),
		})
	}

	return singleElementSet(schemas.MachinePackageCacheRetentionPolicyObjectType(), map[string]attr.Value{
		"strategy":                     types.StringValue(policy.Strategy),
		"quantity_of_packages_to_keep": f.optionalInt64(int64(policy.QuantityOfPackagesToKeep)),
		"package_unit":                 f.optionalString(policy.PackageUnit),
		"quantity_of_versions_to_keep": f.optionalInt64(int64(policy.QuantityOfVersionsToKeep)),
		"version_unit":                 f.optionalString(policy.VersionUnit),
	})
}
