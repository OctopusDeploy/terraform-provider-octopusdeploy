package octopusdeploy_framework

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestKeepKnownDeploymentSettingsSkipsUnknownPlanValues(t *testing.T) {
	newState := projectResourceModel{
		DefaultGuidedFailureMode:        types.StringValue("EnvironmentDefault"),
		DefaultToSkipIfAlreadyInstalled: types.BoolValue(false),
		DeploymentChangesTemplate:       types.StringValue("from api"),
		ReleaseNotesTemplate:            types.StringNull(),
		ConnectivityPolicy:              types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{}}),
		VersioningStrategy:              types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{}}),
	}
	plan := projectResourceModel{
		DefaultGuidedFailureMode:        types.StringValue("On"),
		DefaultToSkipIfAlreadyInstalled: types.BoolUnknown(),
		DeploymentChangesTemplate:       types.StringUnknown(),
		ReleaseNotesTemplate:            types.StringValue("configured"),
		ConnectivityPolicy:              types.ListUnknown(types.ObjectType{AttrTypes: map[string]attr.Type{}}),
		VersioningStrategy:              types.ListUnknown(types.ObjectType{AttrTypes: map[string]attr.Type{}}),
	}

	keepKnownDeploymentSettings(&newState, &plan)

	if newState.DefaultGuidedFailureMode.ValueString() != "On" || newState.ReleaseNotesTemplate.ValueString() != "configured" {
		t.Errorf("known plan values were not kept: %v, %v", newState.DefaultGuidedFailureMode, newState.ReleaseNotesTemplate)
	}
	for name, v := range map[string]attr.Value{
		"default_to_skip_if_already_installed": newState.DefaultToSkipIfAlreadyInstalled,
		"deployment_changes_template":          newState.DeploymentChangesTemplate,
		"connectivity_policy":                  newState.ConnectivityPolicy,
		"versioning_strategy":                  newState.VersioningStrategy,
	} {
		if v.IsUnknown() {
			t.Errorf("%s is unknown; unknown plan values must keep the API value", name)
		}
	}
}
