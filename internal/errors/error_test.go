package errors

import (
	"context"
	goerrors "errors"
	"flag"
	"fmt"
	"net/http"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Accepted so `go test ./... -createSharedContainer=true` does not fail this package.
var _ = flag.Bool("createSharedContainer", false, "unused in this package")

func TestProcessApiErrorV2(t *testing.T) {
	notFound := &core.APIError{StatusCode: http.StatusNotFound, ErrorMessage: "not found"}
	serverError := &core.APIError{StatusCode: http.StatusInternalServerError, ErrorMessage: "boom"}
	plainError := goerrors.New("connection refused")

	tests := []struct {
		name        string
		err         error
		wantErr     error
		wantRemoved bool
	}{
		{name: "no error", err: nil, wantErr: nil, wantRemoved: false},
		{name: "not found removes the resource", err: notFound, wantErr: nil, wantRemoved: true},
		{name: "wrapped not found removes the resource", err: fmt.Errorf("reading: %w", notFound), wantErr: nil, wantRemoved: true},
		{name: "server error is returned", err: serverError, wantErr: serverError, wantRemoved: false},
		{name: "non API error is returned", err: plainError, wantErr: plainError, wantRemoved: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := newReadResponse(t)
			model := schemas.ResourceModel{ID: types.StringValue("Things-1")}

			got := ProcessApiErrorV2(context.Background(), resp, model, tt.err, "thing")

			if got != tt.wantErr {
				t.Errorf("returned error = %v, want %v", got, tt.wantErr)
			}
			if removed := resp.State.Raw.IsNull(); removed != tt.wantRemoved {
				t.Errorf("resource removed from state = %t, want %t", removed, tt.wantRemoved)
			}
		})
	}
}

func newReadResponse(t *testing.T) *resource.ReadResponse {
	t.Helper()

	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}
	return &resource.ReadResponse{
		State: tfsdk.State{
			Schema: schema.Schema{
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{Computed: true},
				},
			},
			Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "Things-1"),
			}),
		},
	}
}
