package util

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// SdkStateUpgrader upgrades state written by the SDKv2 implementation of a resource (schema version 0) to its Plugin
// Framework implementation. Register it under version 0 and give the Framework schema Version 1.
//
// The SDK stored two things the Framework cannot reproduce:
//
//   - Optional, non-computed attributes the configuration left out were stored as zero values ("", false, 0). The
//     Framework keeps them null, so the upgrader turns those zero values into null.
//   - Optional + Computed blocks were filled in from the API even when the configuration had none. A Framework block
//     always matches the configuration, so the upgrader empties each top-level block for which dropBlock returns
//     true. Blocks that are kept have their nested zero values turned into null like top-level attributes.
//
// A user who did configure such a value or block sees a one-time in-place update that writes it back to state.
func SdkStateUpgrader(currentSchema resourceSchema.Schema, dropBlock func(blockName string, elements []any) bool) resource.StateUpgrader {
	return resource.StateUpgrader{
		StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			if req.RawState == nil || req.RawState.JSON == nil {
				resp.Diagnostics.AddError("unable to upgrade state", "the prior state has no JSON representation")
				return
			}

			var state map[string]any
			if err := json.Unmarshal(req.RawState.JSON, &state); err != nil {
				resp.Diagnostics.AddError("unable to upgrade state", fmt.Sprintf("unable to read the prior state: %s", err))
				return
			}

			nullSdkZeroValues(state, currentSchema.Attributes)
			for name, block := range currentSchema.Blocks {
				elements, _ := state[name].([]any)
				if dropBlock != nil && dropBlock(name, elements) {
					state[name] = []any{}
					continue
				}
				if elements == nil {
					elements = []any{}
				}
				for _, element := range elements {
					if object, ok := element.(map[string]any); ok {
						tidySdkBlockElement(object, block)
					}
				}
				state[name] = elements
			}

			upgraded, err := json.Marshal(state)
			if err != nil {
				resp.Diagnostics.AddError("unable to upgrade state", fmt.Sprintf("unable to write the upgraded state: %s", err))
				return
			}
			resp.DynamicValue = &tfprotov6.DynamicValue{JSON: upgraded}
		},
	}
}

func tidySdkBlockElement(object map[string]any, block resourceSchema.Block) {
	var attributes map[string]resourceSchema.Attribute
	var blocks map[string]resourceSchema.Block
	switch b := block.(type) {
	case resourceSchema.ListNestedBlock:
		attributes, blocks = b.NestedObject.Attributes, b.NestedObject.Blocks
	case resourceSchema.SetNestedBlock:
		attributes, blocks = b.NestedObject.Attributes, b.NestedObject.Blocks
	case resourceSchema.SingleNestedBlock:
		attributes, blocks = b.Attributes, b.Blocks
	default:
		return
	}

	nullSdkZeroValues(object, attributes)
	for name, nested := range blocks {
		elements, _ := object[name].([]any)
		if elements == nil {
			elements = []any{}
		}
		for _, element := range elements {
			if nestedObject, ok := element.(map[string]any); ok {
				tidySdkBlockElement(nestedObject, nested)
			}
		}
		object[name] = elements
	}
}

func nullSdkZeroValues(object map[string]any, attributes map[string]resourceSchema.Attribute) {
	for name, attribute := range attributes {
		if !attribute.IsOptional() || attribute.IsComputed() {
			continue
		}
		switch value := object[name].(type) {
		case string:
			if value == "" {
				object[name] = nil
			}
		case bool:
			if !value {
				object[name] = nil
			}
		case float64:
			if value == 0 {
				object[name] = nil
			}
		}
	}
}
