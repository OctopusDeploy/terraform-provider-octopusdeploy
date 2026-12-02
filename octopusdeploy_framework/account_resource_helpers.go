package octopusdeploy_framework

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Helpers for the account resources migrated from the SDK. They map API values to state the way the SDK did, so
// existing state upgrades without a diff.

// accountFrameworkStateKey marks state written by the Plugin Framework version of an account resource. The SDK stored
// an empty string or list for an optional attribute left out of the configuration, so in SDK state an empty value
// can mean either "unset" or "set to empty". Read treats those values as unset until the framework has written the
// state once; from then on an empty value in state was configured.
const accountFrameworkStateKey = "account_state_written_by_framework"

type privateStateGetter interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateStateSetter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// accountStateWrittenBySDK reports whether the state was last written by the SDK version of the resource.
func accountStateWrittenBySDK(ctx context.Context, private privateStateGetter) (bool, diag.Diagnostics) {
	value, diags := private.GetKey(ctx, accountFrameworkStateKey)
	return len(value) == 0, diags
}

func markAccountStateWrittenByFramework(ctx context.Context, private privateStateSetter) diag.Diagnostics {
	return private.SetKey(ctx, accountFrameworkStateKey, []byte(`true`))
}

func nullIfEmptyString(value types.String) types.String {
	if !value.IsUnknown() && value.ValueString() == "" {
		return types.StringNull()
	}

	return value
}

func nullIfEmptyList(value types.List) types.List {
	if !value.IsNull() && !value.IsUnknown() && len(value.Elements()) == 0 {
		return types.ListNull(types.StringType)
	}

	return value
}

func nullIfEmptyMap(value types.Map) types.Map {
	if !value.IsNull() && !value.IsUnknown() && len(value.Elements()) == 0 {
		return types.MapNull(types.StringType)
	}

	return value
}

// flattenAccountOptionalString keeps an optional attribute null when the API returns an empty value and the current
// value is null.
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
