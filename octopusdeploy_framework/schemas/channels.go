package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ChannelsSchema struct{}

var _ EntitySchema = ChannelsSchema{}

type ChannelsDataSourceModel struct {
	Channels    types.List   `tfsdk:"channels"`
	ID          types.String `tfsdk:"id"`
	IDs         types.List   `tfsdk:"ids"`
	PartialName types.String `tfsdk:"partial_name"`
	ProjectID   types.String `tfsdk:"project_id"`
	Skip        types.Int64  `tfsdk:"skip"`
	SpaceID     types.String `tfsdk:"space_id"`
	Take        types.Int64  `tfsdk:"take"`
}

// ChannelsActionPackageObjectType is the type of a channel rule's action_package elements.
func ChannelsActionPackageObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"deployment_action": types.StringType,
		"package_reference": types.StringType,
	}
}

// ChannelsRuleObjectType is the type of a channel's rule elements.
func ChannelsRuleObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"action_package": types.ListType{ElemType: types.ObjectType{AttrTypes: ChannelsActionPackageObjectType()}},
		"id":             types.StringType,
		"tag":            types.StringType,
		"version_range":  types.StringType,
	}
}

// ChannelsChannelObjectType is the type of the channels elements of the channels data source.
func ChannelsChannelObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"description":  types.StringType,
		"id":           types.StringType,
		"is_default":   types.BoolType,
		"lifecycle_id": types.StringType,
		"name":         types.StringType,
		"project_id":   types.StringType,
		"rule":         types.ListType{ElemType: types.ObjectType{AttrTypes: ChannelsRuleObjectType()}},
		"space_id":     types.StringType,
		"tenant_tags":  types.ListType{ElemType: types.StringType},
	}
}

func (c ChannelsSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing channels.",
		Attributes: map[string]datasourceSchema.Attribute{
			"channels": datasourceSchema.ListAttribute{
				Description: "A channel that matches the specified filter(s).",
				ElementType: types.ObjectType{AttrTypes: ChannelsChannelObjectType()},
				Computed:    true,
			},
			"id": datasourceSchema.StringAttribute{
				Description: "The ID of this resource.",
				Computed:    true,
			},
			"ids": GetQueryIDsDatasourceSchema(),
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"project_id": datasourceSchema.StringAttribute{
				Description: "A filter to search by a project ID.",
				Optional:    true,
			},
			"skip": GetQuerySkipDatasourceSchema(),
			"space_id": datasourceSchema.StringAttribute{
				Description: "The space ID associated with this resource.",
				Optional:    true,
				Computed:    true,
			},
			"take": GetQueryTakeDatasourceSchema(),
		},
	}
}

func (c ChannelsSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{}
}
