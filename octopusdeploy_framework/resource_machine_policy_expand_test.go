package octopusdeploy_framework

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machinepolicies"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func healthCheckPolicyAttributes(values map[string]attr.Value) map[string]attr.Value {
	scriptList := types.ListValueMust(types.ObjectType{AttrTypes: schemas.MachineScriptPolicyObjectType()}, []attr.Value{})

	attributes := map[string]attr.Value{
		"bash_health_check_policy":       scriptList,
		"health_check_cron":              types.StringNull(),
		"health_check_cron_timezone":     types.StringValue("UTC"),
		"health_check_interval":          types.Int64Value(int64(24 * time.Hour)),
		"health_check_type":              types.StringValue("RunScript"),
		"powershell_health_check_policy": scriptList,
	}
	for k, v := range values {
		attributes[k] = v
	}

	return attributes
}

func TestMachinePolicyExpandKeepsConfiguredInterval(t *testing.T) {
	policy := expandMachineHealthCheckPolicy(healthCheckPolicyAttributes(nil))

	require.NotNil(t, policy)
	assert.Equal(t, 24*time.Hour, policy.HealthCheckInterval)
	assert.Empty(t, policy.HealthCheckCron)
}

func TestMachinePolicyExpandHonoursExplicitInterval(t *testing.T) {
	policy := expandMachineHealthCheckPolicy(healthCheckPolicyAttributes(map[string]attr.Value{
		"health_check_interval": types.Int64Value(int64(6 * time.Hour)),
	}))

	require.NotNil(t, policy)
	assert.Equal(t, 6*time.Hour, policy.HealthCheckInterval)
	assert.Empty(t, policy.HealthCheckCron)
}

func TestMachinePolicyExpandZeroIntervalMeansNoHealthChecks(t *testing.T) {
	policy := expandMachineHealthCheckPolicy(healthCheckPolicyAttributes(map[string]attr.Value{
		"health_check_interval": types.Int64Value(0),
	}))

	require.NotNil(t, policy)
	assert.Equal(t, time.Duration(0), policy.HealthCheckInterval)
	assert.Empty(t, policy.HealthCheckCron)
}

func TestMachinePolicyExpandCronOmitsInterval(t *testing.T) {
	policy := expandMachineHealthCheckPolicy(healthCheckPolicyAttributes(map[string]attr.Value{
		"health_check_cron": types.StringValue("0 0 0 1 1 * 2099"),
	}))

	require.NotNil(t, policy)
	assert.Equal(t, "0 0 0 1 1 * 2099", policy.HealthCheckCron)
	assert.Equal(t, time.Duration(0), policy.HealthCheckInterval, "a cron schedule must not also send an interval")
}

func TestMachinePolicyExpandCronWinsOverExplicitInterval(t *testing.T) {
	policy := expandMachineHealthCheckPolicy(healthCheckPolicyAttributes(map[string]attr.Value{
		"health_check_cron":     types.StringValue("0 0 0 1 1 * 2099"),
		"health_check_interval": types.Int64Value(int64(6 * time.Hour)),
	}))

	require.NotNil(t, policy)
	assert.Equal(t, "0 0 0 1 1 * 2099", policy.HealthCheckCron)
	assert.Equal(t, time.Duration(0), policy.HealthCheckInterval)
}

// The expanded struct is only half the contract: a zero interval is correct solely because the
// client omits it. Sending "00:00:00" instead would health check every target roughly every minute.
func TestMachinePolicyExpandedPolicyOmitsIntervalOnTheWire(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		block map[string]attr.Value
	}{
		{"no health checks", map[string]attr.Value{"health_check_interval": types.Int64Value(0)}},
		{"cron schedule", map[string]attr.Value{"health_check_cron": types.StringValue("0 0 0 1 1 * 2099")}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			policy := expandMachineHealthCheckPolicy(healthCheckPolicyAttributes(testCase.block))

			data, err := json.Marshal(policy)
			require.NoError(t, err)

			var fields map[string]interface{}
			require.NoError(t, json.Unmarshal(data, &fields))

			_, present := fields["HealthCheckInterval"]
			assert.False(t, present, "HealthCheckInterval must be absent, not \"00:00:00\"")
		})
	}
}

func TestMachinePolicyFlattenRoundTripsThroughExpand(t *testing.T) {
	for _, testCase := range []struct {
		name             string
		interval         time.Duration
		cron             string
		expectedInterval time.Duration
		expectedCron     string
	}{
		{"no health checks", 0, "", 0, ""},
		{"cron", 0, "0 0 0 1 1 * 2099", 0, "0 0 0 1 1 * 2099"},
		{"interval", 6 * time.Hour, "", 6 * time.Hour, ""},
		{"policy carrying both keeps the cron", 24 * time.Hour, "0 0 0 1 1 * 2099", 0, "0 0 0 1 1 * 2099"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			original := machinepolicies.NewMachineHealthCheckPolicy()
			original.HealthCheckInterval = testCase.interval
			original.HealthCheckCron = testCase.cron

			flattened := machinePolicyFlattener{emptyAsNull: true}.healthCheckPolicy(original)
			element, ok := firstSetElement(flattened)
			require.True(t, ok)

			reExpanded := expandMachineHealthCheckPolicy(element)

			require.NotNil(t, reExpanded)
			assert.Equal(t, testCase.expectedInterval, reExpanded.HealthCheckInterval)
			assert.Equal(t, testCase.expectedCron, reExpanded.HealthCheckCron)
		})
	}
}

// A policy block left out on create plans these values, so they must be what the resource reads back after sending
// the client's default policies.
func TestMachinePolicyBlockDefaultsMatchTheClient(t *testing.T) {
	sent := machinepolicies.NewMachinePolicy("defaults")
	flattened := flattenMachinePolicyResource(sent)

	actual := map[string]types.Set{
		"machine_cleanup_policy":                 flattened.MachineCleanupPolicy,
		"machine_connectivity_policy":            flattened.MachineConnectivityPolicy,
		"machine_health_check_policy":            flattened.MachineHealthCheckPolicy,
		"machine_package_cache_retention_policy": flattened.MachinePackageCacheRetentionPolicy,
		"machine_update_policy":                  flattened.MachineUpdatePolicy,
	}

	for name, expected := range schemas.MachinePolicyBlockDefaultElements() {
		element, ok := firstSetElement(actual[name])
		require.True(t, ok, name)
		assert.Equal(t, expected, element, name)
	}
}

func TestMachineUpdatePolicyKubernetesAgentUpdateBehaviorValidation(t *testing.T) {
	attribute := schemas.MachinePolicySchema{}.GetResourceSchema().Blocks["machine_update_policy"].(schema.SetNestedBlock).NestedObject.Attributes["kubernetes_agent_update_behavior"].(schema.StringAttribute)

	validate := func(value string) bool {
		resp := &validator.StringResponse{}
		for _, v := range attribute.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("kubernetes_agent_update_behavior"),
				ConfigValue: types.StringValue(value),
			}, resp)
		}
		return !resp.Diagnostics.HasError()
	}

	for _, value := range []string{"NeverUpdate", "Update", "Block"} {
		require.True(t, validate(value), "expected %s to be valid", value)
	}

	require.False(t, validate("Blocked"), "expected Blocked to be invalid")
}
