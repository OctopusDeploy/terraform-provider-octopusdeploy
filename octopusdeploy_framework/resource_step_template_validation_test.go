package octopusdeploy_framework

import (
	"context"
	"strings"
	"testing"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateStepTemplateParameters_UnknownList(t *testing.T) {
	data := &schemas.StepTemplateTypeResourceModel{
		Parameters: types.ListUnknown(types.ObjectType{
			AttrTypes: schemas.GetStepTemplateParameterTypeAttributes(),
		}),
	}

	diags := validateStepTemplateParameters(context.Background(), data)

	if diags.HasError() {
		t.Errorf("expected no errors for unknown parameters list, got: %v", diags)
	}
}

func TestValidateStepTemplateParameters_NullList(t *testing.T) {
	data := &schemas.StepTemplateTypeResourceModel{
		Parameters: types.ListNull(types.ObjectType{
			AttrTypes: schemas.GetStepTemplateParameterTypeAttributes(),
		}),
	}

	diags := validateStepTemplateParameters(context.Background(), data)

	if diags.HasError() {
		t.Errorf("expected no errors for null parameters list, got: %v", diags)
	}
}

func TestValidateStepTemplateParameters_Valid(t *testing.T) {
	displaySettings, _ := types.MapValue(types.StringType, map[string]attr.Value{
		"Octopus.ControlType": types.StringValue("SingleLineText"),
	})

	paramObj, _ := types.ObjectValue(
		schemas.GetStepTemplateParameterTypeAttributes(),
		map[string]attr.Value{
			"id":                      types.StringValue("test-id"),
			"name":                    types.StringValue("TestParam"),
			"label":                   types.StringValue("Test Parameter"),
			"help_text":               types.StringValue("Help text"),
			"default_value":           types.StringValue("default_value"),
			"default_sensitive_value": types.StringNull(),
			"display_settings":        displaySettings,
		},
	)

	paramList, _ := types.ListValue(
		types.ObjectType{AttrTypes: schemas.GetStepTemplateParameterTypeAttributes()},
		[]attr.Value{paramObj},
	)

	data := &schemas.StepTemplateTypeResourceModel{
		Parameters: paramList,
	}

	diags := validateStepTemplateParameters(context.Background(), data)

	if diags.HasError() {
		t.Errorf("expected no errors for valid parameters, got: %v", diags)
	}
}

func TestValidateStepTemplateParameters_SensitiveWithDefaultValue(t *testing.T) {
	displaySettings, _ := types.MapValue(types.StringType, map[string]attr.Value{
		"Octopus.ControlType": types.StringValue("Sensitive"),
	})

	paramObj, _ := types.ObjectValue(
		schemas.GetStepTemplateParameterTypeAttributes(),
		map[string]attr.Value{
			"id":                      types.StringValue("test-id"),
			"name":                    types.StringValue("TestParam"),
			"label":                   types.StringValue("Test Parameter"),
			"help_text":               types.StringValue("Help text"),
			"default_value":           types.StringValue("default_sensitive_value"),
			"default_sensitive_value": types.StringNull(),
			"display_settings":        displaySettings,
		},
	)

	paramList, _ := types.ListValue(
		types.ObjectType{AttrTypes: schemas.GetStepTemplateParameterTypeAttributes()},
		[]attr.Value{paramObj},
	)

	data := &schemas.StepTemplateTypeResourceModel{
		Parameters: paramList,
	}

	diags := validateStepTemplateParameters(context.Background(), data)

	if !diags.HasError() {
		t.Fatal("expected error for sensitive parameter using default_value")
	}

	found := false
	for _, diag := range diags {
		if diag.Summary() == "Invalid step template parameter configuration" {
			detail := diag.Detail()
			if strings.Contains(detail, "Sensitive") &&
				strings.Contains(detail, "default_value") &&
				strings.Contains(detail, "default_sensitive_value") {
				found = true
				break
			}
		}
	}

	if !found {
		t.Error("expected diagnostic detail to mention Sensitive, default_value, and default_sensitive_value")
	}
}

func TestValidateStepTemplateParameters_NonSensitiveWithSensitiveValue(t *testing.T) {
	displaySettings, _ := types.MapValue(types.StringType, map[string]attr.Value{
		"Octopus.ControlType": types.StringValue("SingleLineText"),
	})

	paramObj, _ := types.ObjectValue(
		schemas.GetStepTemplateParameterTypeAttributes(),
		map[string]attr.Value{
			"id":                      types.StringValue("test-id"),
			"name":                    types.StringValue("TestParam"),
			"label":                   types.StringValue("Test Parameter"),
			"help_text":               types.StringValue("Help text"),
			"default_value":           types.StringNull(),
			"default_sensitive_value": types.StringValue("default_value"),
			"display_settings":        displaySettings,
		},
	)

	paramList, _ := types.ListValue(
		types.ObjectType{AttrTypes: schemas.GetStepTemplateParameterTypeAttributes()},
		[]attr.Value{paramObj},
	)

	data := &schemas.StepTemplateTypeResourceModel{
		Parameters: paramList,
	}

	diags := validateStepTemplateParameters(context.Background(), data)

	if !diags.HasError() {
		t.Fatal("expected error for non-sensitive parameter using default_sensitive_value")
	}

	found := false
	for _, diag := range diags {
		if diag.Summary() == "Invalid step template parameter configuration" {
			detail := diag.Detail()
			if strings.Contains(detail, "Octopus.ControlType") &&
				strings.Contains(detail, "default_sensitive_value") &&
				strings.Contains(detail, "default_value") {
				found = true
				break
			}
		}
	}

	if !found {
		t.Error("expected diagnostic detail to mention Octopus.ControlType, default_sensitive_value, and default_value")
	}
}

// The server stores any parameter Id as sent, and keeps an empty Id on templates installed from the community
// library, so the id attribute must accept these values.
func TestStepTemplateParameterIDValidatorAcceptsServerValues(t *testing.T) {
	idAttribute, ok := schemas.GetStepTemplateParameterResourceSchema("step template").NestedObject.Attributes["id"].(resourceSchema.StringAttribute)
	if !ok {
		t.Fatal("parameters id is not a string attribute")
	}

	for _, value := range []string{"", "621e1584-cdf3-4b67-9204-fc82430c908c", "ABCDEF01-2345-6789-ABCD-EF0123456789", "abc"} {
		for _, v := range idAttribute.Validators {
			response := &validator.StringResponse{}
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("parameters").AtListIndex(0).AtName("id"),
				ConfigValue: types.StringValue(value),
			}, response)
			if response.Diagnostics.HasError() {
				t.Errorf("id %q was rejected: %v", value, response.Diagnostics)
			}
		}
	}
}

func TestMapStepTemplateParametersFromStateIDs(t *testing.T) {
	parameter := func(id, name string) schemas.StepTemplateParameterType {
		return schemas.StepTemplateParameterType{
			ID:                    types.StringValue(id),
			Name:                  types.StringValue(name),
			DefaultValue:          types.StringValue(""),
			DefaultSensitiveValue: types.StringNull(),
			DisplaySettings:       types.MapNull(types.StringType),
		}
	}

	parameters, diags := mapStepTemplateParametersFromState([]schemas.StepTemplateParameterType{parameter("abc", "A"), parameter("ABCDEF01-2345-6789-ABCD-EF0123456789", "B")})
	if diags.HasError() {
		t.Fatalf("non-UUID ids were rejected: %v", diags)
	}
	if parameters[0].ID != "abc" || parameters[1].ID != "ABCDEF01-2345-6789-ABCD-EF0123456789" {
		t.Errorf("ids were not sent as configured: %q, %q", parameters[0].ID, parameters[1].ID)
	}

	// The server replaces an empty id with a new one, which would not match the planned value.
	_, diags = mapStepTemplateParametersFromState([]schemas.StepTemplateParameterType{parameter("", "A"), parameter("", "B")})
	if !diags.HasError() || !strings.Contains(diags.Errors()[0].Detail(), "empty id") {
		t.Errorf("expected an empty id error, got: %v", diags)
	} else if strings.Contains(diags.Errors()[0].Summary(), "ID conflict") {
		t.Errorf("empty ids should not be reported as a conflict: %v", diags)
	}

	_, diags = mapStepTemplateParametersFromState([]schemas.StepTemplateParameterType{parameter("abc", "A"), parameter("abc", "B")})
	if !diags.HasError() {
		t.Error("expected duplicate ids to be rejected")
	}
}
