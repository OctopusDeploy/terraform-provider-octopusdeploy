package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// pollingSubscriptionIDResource generates a random polling subscription ID locally; it makes no API calls. Like the
// SDK resource it replaced, it cannot be imported.
type pollingSubscriptionIDResource struct{}

var _ resource.Resource = &pollingSubscriptionIDResource{}

func NewPollingSubscriptionIDResource() resource.Resource {
	return &pollingSubscriptionIDResource{}
}

func (r *pollingSubscriptionIDResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PollingSubscriptionIDResourceName)
}

func (r *pollingSubscriptionIDResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PollingSubscriptionIDSchema{}.GetResourceSchema()
}

func (r *pollingSubscriptionIDResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PollingSubscriptionIDResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subscriptionID := internal.GenerateRandomCryptoString(20)
	plan.ID = types.StringValue(subscriptionID)
	plan.PollingURI = types.StringValue("poll://" + subscriptionID + "/")

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read keeps the state as it is: every value was generated locally.
func (r *pollingSubscriptionIDResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}

// Update is never planned, as changing dependencies replaces the resource; it keeps the planned values.
func (r *pollingSubscriptionIDResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.PollingSubscriptionIDResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete only removes the resource from state, which the framework does when Delete returns without errors.
func (r *pollingSubscriptionIDResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
