package octopusdeploy_framework

import (
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/variables"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Regression test for #303: the API's IsEditable describes the calling user's permissions, so it must not
// overwrite is_editable in state, or view-only callers see a diff on every variable.
func TestMapVariableToStateKeepsIsEditable(t *testing.T) {
	data := schemas.VariableTypeResourceModel{IsEditable: types.BoolValue(true)}
	variable := variables.NewVariable("Example")
	variable.IsEditable = false

	mapVariableToState(&data, variable)

	if !data.IsEditable.ValueBool() {
		t.Errorf("is_editable = %v, want true: the caller-relative API value must not replace the state value", data.IsEditable)
	}
}
