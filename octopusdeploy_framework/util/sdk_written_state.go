package util

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// Resources migrated from the SDK keep schema version 0, so the last SDK release can still read their state. Some SDK
// state cannot be matched by a Framework schema: an Optional + Computed block the SDK filled in from the API has no
// Framework equivalent, as a Framework block always matches the configuration. Such resources mark the state they
// write in private state. Read clears those blocks once, the first time it sees state without the mark.

// frameworkWrittenStateKey is the private state key that marks state written by the Framework implementation.
const frameworkWrittenStateKey = "framework_written_state"

// PrivateStateGetter reads private state, as resource.ReadRequest.Private does.
type PrivateStateGetter interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

// PrivateStateSetter writes private state, as the Private field of a create, read or update response does.
type PrivateStateSetter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// IsSdkWrittenState reports whether the state was last written by the SDK implementation of the resource.
func IsSdkWrittenState(ctx context.Context, private PrivateStateGetter) (bool, diag.Diagnostics) {
	value, diags := private.GetKey(ctx, frameworkWrittenStateKey)
	return len(value) == 0, diags
}

// MarkFrameworkWrittenState records that the Framework implementation wrote the state.
func MarkFrameworkWrittenState(ctx context.Context, private PrivateStateSetter) diag.Diagnostics {
	return private.SetKey(ctx, frameworkWrittenStateKey, []byte(`true`))
}
