package octopusdeploy_framework

import (
	"context"
	"fmt"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Helpers shared by the deployment target resources and data sources.

// readDeploymentTarget loads a deployment target for a resource's Read. When it returns nil the caller must return:
// the target was removed from state (not found) or an error was reported.
func readDeploymentTarget(ctx context.Context, config *Config, resp *resource.ReadResponse, model schemas.IResourceModel, spaceID string, description string) *machines.DeploymentTarget {
	deploymentTarget, err := machines.GetByID(config.Client, spaceID, model.GetID())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, model, err, description); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("unable to load %s", description), err.Error())
		}
		return nil
	}
	return deploymentTarget
}

// sdkFilledBlocks is a deployment target model with blocks the SDK filled in from the API.
type sdkFilledBlocks interface {
	HasSdkFilledBlocks() bool
	DropSdkBlocks()
}

// dropSdkWrittenBlocks empties the blocks the SDK filled in from the API when the state was last written by the SDK,
// or when they hold SDK values anyway (a 1.22.1 refresh after a rollback keeps the private state mark).
func dropSdkWrittenBlocks(ctx context.Context, private util.PrivateStateGetter, model sdkFilledBlocks) diag.Diagnostics {
	sdkWritten, diags := util.IsSdkWrittenState(ctx, private)
	if !diags.HasError() && (sdkWritten || model.HasSdkFilledBlocks()) {
		model.DropSdkBlocks()
	}
	return diags
}

// readDeploymentTargetsList runs a deployment target data source query and flattens every target into a list item.
func readDeploymentTargetsList(
	ctx context.Context,
	config *Config,
	dataSourceName string,
	query schemas.DeploymentTargetsQueryModel,
	communicationStyles []string,
	elementAttributeTypes map[string]attr.Type,
	flatten func(*machines.DeploymentTarget) (types.Object, diag.Diagnostics),
) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	elementType := types.ObjectType{AttrTypes: elementAttributeTypes}

	machinesQuery := query.ToMachinesQuery(communicationStyles)
	util.DatasourceReading(ctx, dataSourceName, machinesQuery)

	existing, err := machines.Get(config.Client, query.SpaceID.ValueString(), machinesQuery)
	if err != nil {
		diags.AddError(fmt.Sprintf("unable to load %s", dataSourceName), err.Error())
		return types.ListNull(elementType), diags
	}

	util.DatasourceResultCount(ctx, dataSourceName, len(existing.Items))

	elements := make([]attr.Value, 0, len(existing.Items))
	for _, deploymentTarget := range existing.Items {
		element, elementDiags := flatten(deploymentTarget)
		diags.Append(elementDiags...)
		if diags.HasError() {
			return types.ListNull(elementType), diags
		}
		elements = append(elements, element)
	}

	list, listDiags := types.ListValue(elementType, elements)
	diags.Append(listDiags...)
	return list, diags
}

// deploymentTargetsDataSourceID returns the timestamped id the SDK gave deployment target data sources.
func deploymentTargetsDataSourceID(prefix string) types.String {
	return types.StringValue(prefix + " " + time.Now().UTC().String())
}
