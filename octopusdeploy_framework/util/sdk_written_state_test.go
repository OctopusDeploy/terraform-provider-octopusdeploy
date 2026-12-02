package util

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
)

type fakePrivateState map[string][]byte

func (f fakePrivateState) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return f[key], nil
}

func (f fakePrivateState) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	f[key] = value
	return nil
}

func TestSdkWrittenState(t *testing.T) {
	ctx := context.Background()
	private := fakePrivateState{}

	sdkWritten, diags := IsSdkWrittenState(ctx, private)
	assert.False(t, diags.HasError())
	assert.True(t, sdkWritten, "state without the mark was written by the SDK")

	assert.False(t, MarkFrameworkWrittenState(ctx, private).HasError())
	sdkWritten, diags = IsSdkWrittenState(ctx, private)
	assert.False(t, diags.HasError())
	assert.False(t, sdkWritten)
}
