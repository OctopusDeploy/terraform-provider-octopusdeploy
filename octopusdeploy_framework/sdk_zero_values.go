package octopusdeploy_framework

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The SDK could not tell null from a zero value, so state it wrote holds "" and false for optional attributes that
// were never configured. The Plugin Framework keeps them apart, and an optional attribute that is not computed must
// hold exactly what the configuration says, so carrying that "" or false over would plan an update from "" to null
// for every customer that upgrades.
//
// Resources migrated from the SDK therefore mark the state they write in private state. State without the mark was
// written by the SDK, and Read treats its zero values as never configured (null). State with the mark keeps the
// null-or-zero form the configuration gave it.

const frameworkStatePrivateKey = "framework_state"

// privateStateGetter and privateStateSetter are declared in account_resource_helpers.go.

// isSdkWrittenState reports whether the resource's state was last written by the SDK implementation.
func isSdkWrittenState(ctx context.Context, private privateStateGetter) (bool, diag.Diagnostics) {
	value, diags := private.GetKey(ctx, frameworkStatePrivateKey)
	return len(value) == 0, diags
}

// markFrameworkWrittenState records that the Plugin Framework implementation wrote the resource's state.
func markFrameworkWrittenState(ctx context.Context, private privateStateSetter) diag.Diagnostics {
	return private.SetKey(ctx, frameworkStatePrivateKey, []byte(`true`))
}

// nullIfZeroString turns the "" the SDK stored for an unconfigured attribute into null.
func nullIfZeroString(value types.String) types.String {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() == "" {
		return types.StringNull()
	}
	return value
}

// nullIfZeroBool turns the false the SDK stored for an unconfigured attribute into null.
func nullIfZeroBool(value types.Bool) types.Bool {
	if !value.IsNull() && !value.IsUnknown() && !value.ValueBool() {
		return types.BoolNull()
	}
	return value
}

// optionalString maps an API value to an optional, non-computed attribute: the API's "" stays null when the prior
// value (plan or state) was null, so an unconfigured attribute does not plan a change.
func optionalString(value string, prior types.String) types.String {
	if value == "" && prior.IsNull() {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// optionalStringList maps an API value to an optional, non-computed list: an empty API list stays null when the
// prior value (plan or state) was null.
func optionalStringList(values []string, prior types.List) types.List {
	if len(values) == 0 && prior.IsNull() {
		return types.ListNull(types.StringType)
	}
	return stringList(values)
}

// optionalStringSet maps an API value to an optional, non-computed set: an empty API list stays null when the prior
// value (plan or state) was null.
func optionalStringSet(values []string, prior types.Set) types.Set {
	if len(values) == 0 && prior.IsNull() {
		return types.SetNull(types.StringType)
	}
	return types.SetValueMust(types.StringType, toStringValues(values))
}

// stringList maps an API value to a list, which is empty rather than null when the API has no values.
func stringList(values []string) types.List {
	return types.ListValueMust(types.StringType, toStringValues(values))
}

func toStringValues(values []string) []attr.Value {
	result := make([]attr.Value, 0, len(values))
	for _, value := range values {
		result = append(result, types.StringValue(value))
	}
	return result
}

// optionalBool maps an API value to an optional, non-computed attribute: the API's false stays null when the prior
// value (plan or state) was null, so an unconfigured attribute does not plan a change.
func optionalBool(value bool, prior types.Bool) types.Bool {
	if !value && prior.IsNull() {
		return types.BoolNull()
	}
	return types.BoolValue(value)
}
