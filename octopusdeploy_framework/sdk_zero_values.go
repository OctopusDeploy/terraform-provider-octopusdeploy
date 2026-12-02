package octopusdeploy_framework

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// optionalString maps an API value to an optional, non-computed attribute: the API's "" stays null when the prior
// value (plan or state) was null, so an unconfigured attribute does not plan a change.
func optionalString(value string, prior types.String) types.String {
	if value == "" && prior.IsNull() {
		return types.StringNull()
	}
	return types.StringValue(value)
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
