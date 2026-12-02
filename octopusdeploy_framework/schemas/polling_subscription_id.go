package schemas

import (
	"context"

	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PollingSubscriptionIDResourceName = "polling_subscription_id"

type PollingSubscriptionIDSchema struct{}

var _ EntitySchema = PollingSubscriptionIDSchema{}

type PollingSubscriptionIDResourceModel struct {
	ID           types.String `tfsdk:"id"`
	PollingURI   types.String `tfsdk:"polling_uri"`
	Dependencies types.Map    `tfsdk:"dependencies"`
}

func (p PollingSubscriptionIDSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "A unique polling subscription ID that can be used by polling tentacles.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": resourceSchema.StringAttribute{
				Description: "The generated polling subscription ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"polling_uri": resourceSchema.StringAttribute{
				Description: "The URI of the polling subscription ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"dependencies": resourceSchema.MapAttribute{
				Description: "Optional map of dependencies that when modified will trigger a re-creation of this resource.",
				ElementType: types.StringType,
				Optional:    true,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplaceIf(
						dependenciesChanged,
						"Changing the dependencies replaces the polling subscription ID.",
						"Changing the dependencies replaces the polling subscription ID.",
					),
				},
			},
		},
	}
}

// dependenciesChanged replaces the resource only when the dependencies really change. The SDK treated a null and an
// empty map as the same, and stored null for dependencies = {}, so going between the two must not generate a new ID.
func dependenciesChanged(_ context.Context, req planmodifier.MapRequest, resp *mapplanmodifier.RequiresReplaceIfFuncResponse) {
	if len(req.StateValue.Elements()) == 0 && len(req.PlanValue.Elements()) == 0 && !req.PlanValue.IsUnknown() {
		return
	}
	resp.RequiresReplace = true
}

func (p PollingSubscriptionIDSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
