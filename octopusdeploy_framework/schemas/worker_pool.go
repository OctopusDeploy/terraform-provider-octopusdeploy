package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const StaticWorkerPoolResourceName = "static_worker_pool"

// WorkerPoolResourceModel holds the attributes the static and dynamic worker pool resources share.
type WorkerPoolResourceModel struct {
	CanAddWorkers types.Bool   `tfsdk:"can_add_workers"`
	Description   types.String `tfsdk:"description"`
	IsDefault     types.Bool   `tfsdk:"is_default"`
	Name          types.String `tfsdk:"name"`
	SortOrder     types.Int64  `tfsdk:"sort_order"`
	SpaceID       types.String `tfsdk:"space_id"`

	ResourceModel
}

type StaticWorkerPoolSchema struct{}

var _ EntitySchema = StaticWorkerPoolSchema{}

func (s StaticWorkerPoolSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages static worker pools in Octopus Deploy.",
		Attributes:  getWorkerPoolResourceAttributes("static worker pool"),
	}
}

func (s StaticWorkerPoolSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

const DynamicWorkerPoolResourceName = "dynamic_worker_pool"

// DynamicWorkerPoolWorkerTypes are the worker types a dynamic worker pool accepts.
var DynamicWorkerPoolWorkerTypes = []string{
	"Ubuntu1804",
	"Ubuntu2204",
	"Ubuntu2404",
	"UbuntuDefault",
	"Windows2016",
	"Windows2019",
	"Windows2022",
	"Windows2025",
	"WindowsDefault",
}

type DynamicWorkerPoolResourceModel struct {
	WorkerType types.String `tfsdk:"worker_type"`

	WorkerPoolResourceModel
}

type DynamicWorkerPoolSchema struct{}

var _ EntitySchema = DynamicWorkerPoolSchema{}

func (s DynamicWorkerPoolSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := getWorkerPoolResourceAttributes("dynamic worker pool")
	attributes["worker_type"] = resourceSchema.StringAttribute{
		Required: true,
		Validators: []validator.String{
			stringvalidator.OneOf(DynamicWorkerPoolWorkerTypes...),
		},
	}

	return resourceSchema.Schema{
		Description: "This resource manages dynamic worker pools in Octopus Deploy.",
		Attributes:  attributes,
	}
}

func (s DynamicWorkerPoolSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

// getWorkerPoolResourceAttributes returns the attributes the static and dynamic worker pool resources share. They
// match the SDK schema the resources used to have.
func getWorkerPoolResourceAttributes(resourceDescription string) map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"can_add_workers": resourceSchema.BoolAttribute{
			Computed: true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"description": GetDescriptionResourceSchema(resourceDescription),
		"id":          GetIdResourceSchema(),
		"is_default": resourceSchema.BoolAttribute{
			Optional: true,
			Computed: true,
			Default:  booldefault.StaticBool(false),
		},
		"name": GetNameResourceSchema(true),
		"sort_order": resourceSchema.Int64Attribute{
			Description: "The order number to sort a dynamic worker pool.",
			Optional:    true,
			Computed:    true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"space_id": resourceSchema.StringAttribute{
			Description: "The space ID associated with this resource.",
			Optional:    true,
			Computed:    true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier.RequiresReplace(),
			},
		},
	}
}
