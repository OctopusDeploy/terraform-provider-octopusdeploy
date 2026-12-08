package util

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestNullUnknownRawValues(t *testing.T) {
	nestedType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"flag": tftypes.Bool}}
	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":     tftypes.String,
		"name":   tftypes.String,
		"tags":   tftypes.List{ElementType: tftypes.String},
		"nested": nestedType,
	}}
	input := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name":   tftypes.NewValue(tftypes.String, "runbook"),
		"tags":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, tftypes.UnknownValue),
		"nested": tftypes.NewValue(nestedType, map[string]tftypes.Value{"flag": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)}),
	})

	result, err := NullUnknownRawValues(input)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if !result.IsFullyKnown() {
		t.Fatalf("expected all values to be known, got %s", result)
	}

	expected := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":     tftypes.NewValue(tftypes.String, nil),
		"name":   tftypes.NewValue(tftypes.String, "runbook"),
		"tags":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"nested": tftypes.NewValue(nestedType, map[string]tftypes.Value{"flag": tftypes.NewValue(tftypes.Bool, nil)}),
	})
	if !result.Equal(expected) {
		t.Fatalf("expected %s, got %s", expected, result)
	}
}
