package schemas

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestPlatformHubGitRefRequiresReplace(t *testing.T) {
	cases := []struct {
		name            string
		state           types.String
		plan            types.String
		requiresReplace bool
		warning         bool
	}{
		{"same branch", types.StringValue("main"), types.StringValue("main"), false, false},
		{"same branch written in full", types.StringValue("main"), types.StringValue("refs/heads/main"), false, false},
		{"same branch written short", types.StringValue("refs/heads/feature"), types.StringValue("feature"), false, false},
		{"another branch", types.StringValue("main"), types.StringValue("feature"), true, true},
		{"another branch written in full", types.StringValue("main"), types.StringValue("refs/heads/feature"), true, true},
		{"unknown branch", types.StringValue("main"), types.StringUnknown(), true, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := planPlatformHubGitRef(t, platformHubGitRefRequiresReplace("consequences"), c.state, c.plan, false)
			require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
			require.Equal(t, c.requiresReplace, resp.RequiresReplace)
			require.Equal(t, c.warning, resp.Diagnostics.WarningsCount() == 1)
		})
	}

	t.Run("no warning when none is given", func(t *testing.T) {
		resp := planPlatformHubGitRef(t, platformHubGitRefRequiresReplace(""), types.StringValue("main"), types.StringValue("feature"), false)
		require.True(t, resp.RequiresReplace)
		require.Empty(t, resp.Diagnostics)
	})

	t.Run("create", func(t *testing.T) {
		resp := planPlatformHubGitRef(t, platformHubGitRefRequiresReplace("consequences"), types.StringNull(), types.StringValue("main"), true)
		require.False(t, resp.RequiresReplace)
		require.Empty(t, resp.Diagnostics)
	})
}

// planPlatformHubGitRef runs a git_ref plan modifier. create leaves the prior state null, as for a new resource.
func planPlatformHubGitRef(t *testing.T, modifier planmodifier.String, state types.String, plan types.String, create bool) *planmodifier.StringResponse {
	t.Helper()
	ctx := context.Background()
	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"git_ref": tftypes.String}}
	toObject := func(value types.String) tftypes.Value {
		raw, err := value.ToTerraformValue(ctx)
		require.NoError(t, err)
		return tftypes.NewValue(objectType, map[string]tftypes.Value{"git_ref": raw})
	}

	stateRaw := toObject(state)
	if create {
		stateRaw = tftypes.NewValue(objectType, nil)
	}

	req := planmodifier.StringRequest{
		Path:       path.Root("git_ref"),
		StateValue: state,
		PlanValue:  plan,
		State:      tfsdk.State{Raw: stateRaw},
		Plan:       tfsdk.Plan{Raw: toObject(plan)},
	}
	resp := &planmodifier.StringResponse{PlanValue: plan, Diagnostics: diag.Diagnostics{}}
	modifier.PlanModifyString(ctx, req, resp)
	return resp
}
