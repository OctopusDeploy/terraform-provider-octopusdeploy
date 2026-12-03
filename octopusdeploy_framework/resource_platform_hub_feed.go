package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// platformHubFeed describes one Platform Hub feed resource: its Terraform model M and the client feed type F it
// manages. All Platform Hub feeds share one API endpoint, so the resources only differ in how they convert.
type platformHubFeed[M schemas.IResourceModel, F platformhubfeeds.IPlatformHubFeed] struct {
	resourceName string
	schema       func() resourceSchema.Schema
	// expand builds the feed to send from the plan. The resource sets its ID.
	expand func(model *M) (F, error)
	// flatten copies the feed the server returned into the model, which holds the plan or prior state.
	flatten func(feed F, model *M)
}

type platformHubFeedResource[M schemas.IResourceModel, F platformhubfeeds.IPlatformHubFeed] struct {
	*Config
	platformHubFeed[M, F]
}

var _ resource.ResourceWithImportState = &platformHubFeedResource[schemas.PlatformHubDockerContainerRegistryFeedModel, *platformhubfeeds.PlatformHubDockerFeed]{}

func newPlatformHubFeedResource[M schemas.IResourceModel, F platformhubfeeds.IPlatformHubFeed](feed platformHubFeed[M, F]) resource.Resource {
	return &platformHubFeedResource[M, F]{platformHubFeed: feed}
}

func (r *platformHubFeedResource[M, F]) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(r.resourceName)
}

func (r *platformHubFeedResource[M, F]) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.schema()
}

func (r *platformHubFeedResource[M, F]) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubFeedResource[M, F]) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *platformHubFeedResource[M, F]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	feed, err := r.expand(&plan)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub feed", err.Error())
		return
	}

	tflog.Debug(ctx, "Creating Platform Hub feed", map[string]interface{}{"name": feed.GetName(), "type": feed.GetFeedType()})

	created, err := platformhubfeeds.Add(r.Client, feed)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub feed", err.Error())
		return
	}

	typed, ok := platformHubFeedAs[F](created, &resp.Diagnostics)
	if !ok {
		return
	}
	r.flatten(typed, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubFeedResource[M, F]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state M
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	feed, err := platformhubfeeds.GetByID(r.Client, state.GetID())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "platform hub feed"); err != nil {
			resp.Diagnostics.AddError("Error reading Platform Hub feed", err.Error())
		}
		return
	}

	typed, ok := platformHubFeedAs[F](feed, &resp.Diagnostics)
	if !ok {
		return
	}
	r.flatten(typed, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubFeedResource[M, F]) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	var id types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}

	feed, err := r.expand(&plan)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub feed", err.Error())
		return
	}
	feed.SetID(id.ValueString())

	tflog.Debug(ctx, "Updating Platform Hub feed", map[string]interface{}{"id": feed.GetID()})

	updated, err := platformhubfeeds.Update(r.Client, feed)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub feed", err.Error())
		return
	}

	typed, ok := platformHubFeedAs[F](updated, &resp.Diagnostics)
	if !ok {
		return
	}
	r.flatten(typed, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubFeedResource[M, F]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var id types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := platformhubfeeds.Delete(r.Client, id.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting Platform Hub feed", err.Error())
	}
}

// platformHubFeedAs returns feed as F, the feed type a resource manages. When the server returns another type, such
// as when importing the ID of a different kind of feed, it reports an error naming that type instead.
func platformHubFeedAs[F platformhubfeeds.IPlatformHubFeed](feed platformhubfeeds.IPlatformHubFeed, diags *diag.Diagnostics) (F, bool) {
	typed, ok := feed.(F)
	if !ok {
		diags.AddError("Unexpected Platform Hub feed type", fmt.Sprintf("Platform Hub feed %s is a %s feed, which this resource does not manage", feed.GetID(), feed.GetFeedType()))
	}
	return typed, ok
}

// platformHubFeedString keeps a null optional value null when the server returns it empty.
func platformHubFeedString(value string) types.String {
	return util.StringOrNull(value)
}

// platformHubFeedStringList flattens a list the user may leave out, keeping it null when the server returns it empty.
func platformHubFeedStringList(prior types.List, values []string) types.List {
	if len(values) == 0 && prior.IsNull() {
		return prior
	}
	return util.StringListKeepingOrder(prior, values)
}

// platformHubFeedAcquisitionLocations flattens the package acquisition locations, which the server sets by feed type.
func platformHubFeedAcquisitionLocations(values []string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}

// platformHubFeedSecret sends a configured secret. Leaving it out sends nothing, which clears the stored secret.
func platformHubFeedSecret(value types.String) *core.SensitiveValue {
	return platformHubSensitiveValue(value)
}
