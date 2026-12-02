package util

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// StringKeepingNull maps an API value onto an Optional, non-computed string attribute. The API returns "" for a
// value that was never set, so an empty value keeps the prior representation: null stays null and "" stays "".
func StringKeepingNull(prior types.String, value string) types.String {
	if value == "" && (prior.IsNull() || prior.IsUnknown()) {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// StringListKeepingOrder flattens an API list of strings, keeping the prior list when it holds the same values in a
// different order. This stops a reordering by the server from showing up as a change.
func StringListKeepingOrder(prior types.List, values []string) types.List {
	if !prior.IsNull() && !prior.IsUnknown() && sameStringElements(ExpandStringList(prior), values) {
		return prior
	}
	return FlattenStringList(values)
}

func sameStringElements(a []string, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[string]int, len(a))
	for _, value := range a {
		counts[value]++
	}
	for _, value := range b {
		counts[value]--
		if counts[value] < 0 {
			return false
		}
	}
	return true
}

// NullUnknownValues returns the value with every unknown value inside it replaced by null. After an apply, a
// computed value the provider does not set must still be known; null is a valid result for it.
func NullUnknownValues(ctx context.Context, value attr.Value) attr.Value {
	if value == nil {
		return nil
	}

	if value.IsUnknown() {
		valueType := value.Type(ctx)
		nullValue, err := valueType.ValueFromTerraform(ctx, tftypes.NewValue(valueType.TerraformType(ctx), nil))
		if err != nil {
			return value
		}
		return nullValue
	}

	if value.IsNull() {
		return value
	}

	switch v := value.(type) {
	case types.List:
		elements := make([]attr.Value, 0, len(v.Elements()))
		for _, element := range v.Elements() {
			elements = append(elements, NullUnknownValues(ctx, element))
		}
		return types.ListValueMust(v.ElementType(ctx), elements)
	case types.Set:
		elements := make([]attr.Value, 0, len(v.Elements()))
		for _, element := range v.Elements() {
			elements = append(elements, NullUnknownValues(ctx, element))
		}
		return types.SetValueMust(v.ElementType(ctx), elements)
	case types.Object:
		attributes := make(map[string]attr.Value, len(v.Attributes()))
		for name, attribute := range v.Attributes() {
			attributes[name] = NullUnknownValues(ctx, attribute)
		}
		return types.ObjectValueMust(v.AttributeTypes(ctx), attributes)
	}

	return value
}
