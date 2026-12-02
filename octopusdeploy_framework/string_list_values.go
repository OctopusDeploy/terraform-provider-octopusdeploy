package octopusdeploy_framework

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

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
