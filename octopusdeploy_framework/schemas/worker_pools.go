package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkerPoolsSchema struct{}

var _ EntitySchema = WorkerPoolsSchema{}

type WorkerPoolsDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	IDs         types.List   `tfsdk:"ids"`
	Name        types.String `tfsdk:"name"`
	PartialName types.String `tfsdk:"partial_name"`
	Skip        types.Int64  `tfsdk:"skip"`
	SpaceID     types.String `tfsdk:"space_id"`
	Take        types.Int64  `tfsdk:"take"`
	WorkerPools types.List   `tfsdk:"worker_pools"`
}

// WorkerPoolObjectType is the type of the worker_pools elements, which describe static and dynamic worker pools.
func WorkerPoolObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"can_add_workers":  types.BoolType,
		"description":      types.StringType,
		"id":               types.StringType,
		"is_default":       types.BoolType,
		"name":             types.StringType,
		"sort_order":       types.Int64Type,
		"space_id":         types.StringType,
		"worker_pool_type": types.StringType,
		"worker_type":      types.StringType,
	}
}

func (w WorkerPoolsSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing worker pools.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id": datasourceSchema.StringAttribute{
				Description: "The ID of this resource.",
				Computed:    true,
			},
			"ids": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of IDs.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"name": datasourceSchema.StringAttribute{
				Description: "A filter to search by name.",
				Optional:    true,
			},
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"skip": GetQuerySkipDatasourceSchema(),
			"space_id": datasourceSchema.StringAttribute{
				Description: "The space ID associated with this resource.",
				Optional:    true,
				Computed:    true,
			},
			"take": GetQueryTakeDatasourceSchema(),
			"worker_pools": datasourceSchema.ListAttribute{
				Description: "A list of worker pools that match the filter(s).",
				ElementType: types.ObjectType{AttrTypes: WorkerPoolObjectType()},
				Computed:    true,
			},
		},
	}
}

func (w WorkerPoolsSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{}
}
