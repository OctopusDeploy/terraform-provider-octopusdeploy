package schemas

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestVariableOwnerChanged(t *testing.T) {
	null := types.StringNull()
	unknown := types.StringUnknown()
	projectA := types.StringValue("Projects-1")
	projectB := types.StringValue("Projects-2")

	tests := []struct {
		name                                                     string
		stateProjectID, stateOwnerID, planProjectID, planOwnerID types.String
		expected                                                 bool
	}{
		{"owner_id unchanged", null, projectA, null, projectA, false},
		{"owner_id changed", null, projectA, null, projectB, true},
		{"project_id changed", projectA, null, projectB, null, true},
		{"migrate project_id to owner_id with same value", projectA, null, null, projectA, false},
		{"migrate owner_id to project_id with same value", null, projectA, projectA, null, false},
		{"migrate project_id to owner_id with different value", projectA, null, null, projectB, true},
		{"owner unknown at plan time", null, projectA, null, unknown, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := VariableOwnerChanged(test.stateProjectID, test.stateOwnerID, test.planProjectID, test.planOwnerID)
			if actual != test.expected {
				t.Errorf("expected %t, got %t", test.expected, actual)
			}
		})
	}
}
