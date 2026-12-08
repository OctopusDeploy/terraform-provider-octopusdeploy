package util

import (
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// NullUnknownRawValues returns a copy of the raw Terraform value with every unknown value (at any depth) replaced by null.
// Use it when a resource must save a planned value as state without having values from the API to fill
// in computed attributes, because Terraform rejects unknown values in state after apply.
func NullUnknownRawValues(value tftypes.Value) (tftypes.Value, error) {
	return tftypes.Transform(value, func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !v.IsKnown() {
			return tftypes.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
}
