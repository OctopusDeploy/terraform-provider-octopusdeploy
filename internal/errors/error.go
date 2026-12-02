package errors

import (
	"context"
	goerrors "errors"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"log"
	"net/http"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
)

func DeleteFromStateV2(ctx context.Context, resp *resource.ReadResponse, resource schemas.IResourceModel, resourceDescription string) error {
	log.Printf("[INFO] %s (%s) not found; deleting from state", resourceDescription, resource.GetID())
	resp.State.RemoveResource(ctx)
	return nil
}

// ProcessApiErrorV2 handles an error returned while reading a resource. A 404 from the API removes the resource from
// state and returns nil, so Terraform plans to recreate it. Any other error is returned for the caller to report.
func ProcessApiErrorV2(ctx context.Context, resp *resource.ReadResponse, resource schemas.IResourceModel, err error, resourceDescription string) error {
	if err == nil {
		return nil
	}

	var apiError *core.APIError
	if goerrors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound {
		return DeleteFromStateV2(ctx, resp, resource, resourceDescription)
	}

	return err
}
