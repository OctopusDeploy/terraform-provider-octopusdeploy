package planmodifiers

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNullOrEmptyList(t *testing.T) {
	empty := types.ListValueMust(types.StringType, []attr.Value{})
	one := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("space")})
	null := types.ListNull(types.StringType)
	unknown := types.ListUnknown(types.StringType)

	tests := map[string]struct {
		config, state, want types.List
	}{
		"unset, null state":      {config: null, state: null, want: null},
		"unset, empty state":     {config: null, state: empty, want: empty},
		"unset, non-empty state": {config: null, state: one, want: null},
		"set to empty":           {config: empty, state: null, want: empty},
		"set":                    {config: one, state: empty, want: one},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			plan := tt.config
			if tt.config.IsNull() {
				plan = unknown
			}
			resp := &planmodifier.ListResponse{PlanValue: plan}
			NullOrEmptyList().PlanModifyList(context.Background(), planmodifier.ListRequest{ConfigValue: tt.config, StateValue: tt.state, PlanValue: plan}, resp)
			if !resp.PlanValue.Equal(tt.want) {
				t.Errorf("planned %s, want %s", resp.PlanValue, tt.want)
			}
		})
	}
}

func TestNullOrEmptyMap(t *testing.T) {
	empty := types.MapValueMust(types.StringType, map[string]attr.Value{})
	one := types.MapValueMust(types.StringType, map[string]attr.Value{"a": types.StringValue("b")})
	null := types.MapNull(types.StringType)
	unknown := types.MapUnknown(types.StringType)

	tests := map[string]struct {
		config, state, want types.Map
	}{
		"unset, null state":      {config: null, state: null, want: null},
		"unset, empty state":     {config: null, state: empty, want: empty},
		"unset, non-empty state": {config: null, state: one, want: null},
		"set to empty":           {config: empty, state: null, want: empty},
		"set":                    {config: one, state: empty, want: one},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			plan := tt.config
			if tt.config.IsNull() {
				plan = unknown
			}
			resp := &planmodifier.MapResponse{PlanValue: plan}
			NullOrEmptyMap().PlanModifyMap(context.Background(), planmodifier.MapRequest{ConfigValue: tt.config, StateValue: tt.state, PlanValue: plan}, resp)
			if !resp.PlanValue.Equal(tt.want) {
				t.Errorf("planned %s, want %s", resp.PlanValue, tt.want)
			}
		})
	}
}
