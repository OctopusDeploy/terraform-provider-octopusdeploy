package octopusdeploy_framework

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Helpers for the account resources migrated from the SDK. They map API values to state the way the SDK did, so
// existing state upgrades without a diff.

// privateStateGetter and privateStateSetter are used by sdk_zero_values.go.
type privateStateGetter interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateStateSetter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// flattenAccountOptionalString keeps an optional attribute without a default null when the API returns an empty value
// and the current value is null.
func flattenAccountOptionalString(value string, current types.String) types.String {
	if value == "" && current.IsNull() {
		return types.StringNull()
	}

	return types.StringValue(value)
}

// flattenAccountAzureEnvironment maps azure_environment. The SDK never sent it to the API, so a configured value only
// produced a diff on every plan; keeping the configured value when the API returns none lets the apply succeed
// instead of failing with an inconsistent result.
func flattenAccountAzureEnvironment(value string, current types.String) types.String {
	if value == "" && !current.IsNull() && !current.IsUnknown() {
		return current
	}

	return types.StringValue(value)
}

// flattenAccountStringList returns the API's list, keeping a configured empty list as empty and anything else that is
// empty as null.
func flattenAccountStringList(values []string, current types.List) types.List {
	if len(values) == 0 {
		if !current.IsNull() && !current.IsUnknown() && len(current.Elements()) == 0 {
			return current
		}

		return types.ListNull(types.StringType)
	}

	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = types.StringValue(v)
	}

	return types.ListValueMust(types.StringType, elements)
}

// flattenAccountStringMap returns the API's map, keeping a configured empty map as empty and anything else that is
// empty as null.
func flattenAccountStringMap(values map[string]string, current types.Map) types.Map {
	if len(values) == 0 {
		if !current.IsNull() && !current.IsUnknown() && len(current.Elements()) == 0 {
			return current
		}

		return types.MapNull(types.StringType)
	}

	elements := make(map[string]attr.Value, len(values))
	for k, v := range values {
		elements[k] = types.StringValue(v)
	}

	return types.MapValueMust(types.StringType, elements)
}
