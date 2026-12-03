package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Platform Hub feed resources mirror the attributes of the matching space feed resources, without space_id. The
// server sets the package acquisition locations of a Platform Hub feed from its type, so they are read only.

// platformHubFeedSchema returns a Platform Hub feed resource schema with the attributes every feed has.
func platformHubFeedSchema(kind string, attributes map[string]resourceSchema.Attribute) resourceSchema.Schema {
	attributes["id"] = GetIdResourceSchema()
	attributes["name"] = resourceSchema.StringAttribute{
		Description: "The name of this feed, unique across Platform Hub (at most 44 characters).",
		Required:    true,
		Validators:  []validator.String{stringvalidator.LengthBetween(1, 44)},
	}
	return resourceSchema.Schema{
		Description: "This resource manages a Platform Hub " + kind + " in Octopus Deploy. Platform Hub feeds are available to all spaces.",
		Attributes:  attributes,
	}
}

func getPlatformHubFeedPackageAcquisitionLocationOptionsSchema() resourceSchema.Attribute {
	return resourceSchema.ListAttribute{
		Description:   "Where packages from this feed can be acquired, set by the server from the feed type.",
		Computed:      true,
		ElementType:   types.StringType,
		PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
	}
}

// spaceFeedAttribute returns an attribute of a space feed resource schema, so a Platform Hub feed resource declares
// it the same way.
func spaceFeedAttribute(spaceFeed EntitySchema, name string) resourceSchema.Attribute {
	return spaceFeed.GetResourceSchema().Attributes[name]
}

// platformHubFeedNoDatasource is the empty data source schema of the Platform Hub feeds, which have no data sources.
func platformHubFeedNoDatasource() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
