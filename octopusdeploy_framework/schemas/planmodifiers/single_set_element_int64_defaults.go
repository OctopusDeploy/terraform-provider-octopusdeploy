// Package planmodifiers contains custom plan modifiers for the Terraform provider.
package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// SingleSetElementInt64Defaults returns a plan modifier for a set nested block that holds at most one element. It plans
// the given default for each int64 attribute of the element that is not configured.
//
// Use it instead of attribute defaults when an element has more than one defaulted attribute: the framework looks set
// elements up by value, so once it has applied one default it no longer finds the configured value of the next
// attribute and replaces it with that attribute's default too.
func SingleSetElementInt64Defaults(defaults map[string]int64) planmodifier.Set {
	return singleSetElementInt64DefaultsModifier{defaults: defaults}
}

type singleSetElementInt64DefaultsModifier struct {
	defaults map[string]int64
}

func (m singleSetElementInt64DefaultsModifier) Description(_ context.Context) string {
	return "Plans default values for the unconfigured int64 attributes of the single element of a set nested block."
}

func (m singleSetElementInt64DefaultsModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m singleSetElementInt64DefaultsModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}

	configElements := req.ConfigValue.Elements()
	planElements := req.PlanValue.Elements()
	if len(configElements) != 1 || len(planElements) != 1 {
		return
	}

	configObject, ok := configElements[0].(types.Object)
	if !ok {
		return
	}
	planObject, ok := planElements[0].(types.Object)
	if !ok || planObject.IsNull() || planObject.IsUnknown() {
		return
	}

	configAttributes := configObject.Attributes()
	planAttributes := make(map[string]attr.Value, len(planObject.Attributes()))
	for name, value := range planObject.Attributes() {
		planAttributes[name] = value
	}

	for name, defaultValue := range m.defaults {
		if configValue, ok := configAttributes[name]; ok && configValue.IsNull() {
			planAttributes[name] = types.Int64Value(defaultValue)
		}
	}

	element, diags := types.ObjectValue(planObject.AttributeTypes(ctx), planAttributes)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}

	planValue, diags := types.SetValue(req.PlanValue.ElementType(ctx), []attr.Value{element})
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}

	resp.PlanValue = planValue
}
