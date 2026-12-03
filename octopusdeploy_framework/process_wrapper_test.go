package octopusdeploy_framework

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestIsProcessNotFound(t *testing.T) {
	notFound := &core.APIError{StatusCode: http.StatusNotFound, ErrorMessage: "not found"}
	serverError := &core.APIError{StatusCode: http.StatusInternalServerError, ErrorMessage: "boom"}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "not found", err: notFound, want: true},
		{name: "wrapped not found", err: fmt.Errorf("loading: %w", notFound), want: true},
		{name: "server error", err: serverError, want: false},
		{name: "non API error", err: errors.New("connection refused"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := diag.Diagnostics{newProcessLoadDiagnostic("Unable to load process", tt.err)}

			if !diags.HasError() {
				t.Errorf("diagnostics have no error")
			}
			if got := isProcessNotFound(diags); got != tt.want {
				t.Errorf("isProcessNotFound() = %t, want %t", got, tt.want)
			}
		})
	}
}
