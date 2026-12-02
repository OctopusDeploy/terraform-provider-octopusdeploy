package util

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSdkStateUpgrader(t *testing.T) {
	schema := resourceSchema.Schema{
		Attributes: map[string]resourceSchema.Attribute{
			"id":       resourceSchema.StringAttribute{Computed: true},
			"name":     resourceSchema.StringAttribute{Required: true},
			"proxy_id": resourceSchema.StringAttribute{Optional: true},
			"enabled":  resourceSchema.BoolAttribute{Optional: true},
			"port":     resourceSchema.Int64Attribute{Optional: true},
			"status":   resourceSchema.StringAttribute{Optional: true, Computed: true},
		},
		Blocks: map[string]resourceSchema.Block{
			"endpoint": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{"host": resourceSchema.StringAttribute{Optional: true}},
				},
			},
			"destination": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"type": resourceSchema.StringAttribute{Optional: true},
						"path": resourceSchema.StringAttribute{Optional: true},
					},
				},
			},
		},
	}

	sdkState := `{
		"id": "Machines-1",
		"name": "target",
		"proxy_id": "",
		"enabled": false,
		"port": 0,
		"status": "",
		"endpoint": [{"host": "example.com"}],
		"destination": [{"type": "FileSystem", "path": ""}]
	}`

	upgrader := SdkStateUpgrader(schema, func(blockName string, _ []any) bool { return blockName == "endpoint" })
	resp := &resource.UpgradeStateResponse{}
	upgrader.StateUpgrader(context.Background(), resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(sdkState)}}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	require.NotNil(t, resp.DynamicValue)

	var upgraded map[string]any
	require.NoError(t, json.Unmarshal(resp.DynamicValue.JSON, &upgraded))

	assert.Equal(t, "Machines-1", upgraded["id"])
	assert.Equal(t, "target", upgraded["name"])
	assert.Nil(t, upgraded["proxy_id"], "an empty optional string becomes null")
	assert.Nil(t, upgraded["enabled"], "a false optional bool becomes null")
	assert.Nil(t, upgraded["port"], "a zero optional number becomes null")
	assert.Equal(t, "", upgraded["status"], "computed values are kept")
	assert.Equal(t, []any{}, upgraded["endpoint"], "dropped blocks are emptied")
	assert.Equal(t, []any{map[string]any{"type": "FileSystem", "path": nil}}, upgraded["destination"], "kept blocks have their zero values nulled")
}
