package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The SDK wrote an unset optional list or map as null on create but as empty after a later refresh. These modifiers
// plan an unset attribute as null, or as the empty value already in state, so either form plans no change. They need
// the attribute to be Optional and Computed.

// NullOrEmptyList plans an unset list attribute as null, or as the empty list in state.
func NullOrEmptyList() planmodifier.List {
	return nullOrEmptyListModifier{}
}

// NullOrEmptyMap plans an unset map attribute as null, or as the empty map in state.
func NullOrEmptyMap() planmodifier.Map {
	return nullOrEmptyMapModifier{}
}

type nullOrEmptyListModifier struct{}

func (nullOrEmptyListModifier) Description(context.Context) string {
	return "An unset value is planned as null, or as the empty list in state."
}

func (m nullOrEmptyListModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (nullOrEmptyListModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	if !req.StateValue.IsNull() && !req.StateValue.IsUnknown() && len(req.StateValue.Elements()) == 0 {
		resp.PlanValue = req.StateValue
		return
	}
	resp.PlanValue = types.ListNull(req.PlanValue.ElementType(ctx))
}

type nullOrEmptyMapModifier struct{}

func (nullOrEmptyMapModifier) Description(context.Context) string {
	return "An unset value is planned as null, or as the empty map in state."
}

func (m nullOrEmptyMapModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (nullOrEmptyMapModifier) PlanModifyMap(ctx context.Context, req planmodifier.MapRequest, resp *planmodifier.MapResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	if !req.StateValue.IsNull() && !req.StateValue.IsUnknown() && len(req.StateValue.Elements()) == 0 {
		resp.PlanValue = req.StateValue
		return
	}
	resp.PlanValue = types.MapNull(req.PlanValue.ElementType(ctx))
}
