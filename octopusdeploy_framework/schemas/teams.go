package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type TeamsSchema struct{}

var _ EntitySchema = TeamsSchema{}

type TeamsDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	IDs           types.List   `tfsdk:"ids"`
	IncludeSystem types.Bool   `tfsdk:"include_system"`
	PartialName   types.String `tfsdk:"partial_name"`
	Skip          types.Int64  `tfsdk:"skip"`
	Spaces        types.List   `tfsdk:"spaces"`
	Take          types.Int64  `tfsdk:"take"`
	Teams         types.List   `tfsdk:"teams"`
}

// TeamsExternalSecurityGroupObjectType is the type of a team's external_security_group elements.
func TeamsExternalSecurityGroupObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"display_id_and_name": types.BoolType,
		"display_name":        types.StringType,
		"id":                  types.StringType,
	}
}

// TeamsTeamObjectType is the type of the teams elements of the teams data source.
func TeamsTeamObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"can_be_deleted":          types.BoolType,
		"can_be_renamed":          types.BoolType,
		"can_change_members":      types.BoolType,
		"can_change_roles":        types.BoolType,
		"description":             types.StringType,
		"external_security_group": types.ListType{ElemType: types.ObjectType{AttrTypes: TeamsExternalSecurityGroupObjectType()}},
		"id":                      types.StringType,
		"name":                    types.StringType,
		"space_id":                types.StringType,
		"users":                   types.SetType{ElemType: types.StringType},
	}
}

func (t TeamsSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		// The SDK data source had this description, so it is kept.
		Description: "Provides information about existing users.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id": datasourceSchema.StringAttribute{
				Description: "An auto-generated identifier that includes the timestamp when this data source was last modified.",
				Computed:    true,
			},
			"ids": GetQueryIDsDatasourceSchema(),
			"include_system": datasourceSchema.BoolAttribute{
				Description: "A filter to include system teams.",
				Optional:    true,
			},
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"skip": GetQuerySkipDatasourceSchema(),
			"spaces": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of space IDs.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"take": GetQueryTakeDatasourceSchema(),
			"teams": datasourceSchema.ListAttribute{
				Description: "A list of teams that match the filter(s).",
				ElementType: types.ObjectType{AttrTypes: TeamsTeamObjectType()},
				Computed:    true,
			},
		},
	}
}

func (t TeamsSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{}
}
