package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const UserRoleResourceName = "user_role"

type UserRoleSchema struct{}

var _ EntitySchema = UserRoleSchema{}

type UserRoleResourceModel struct {
	CanBeDeleted                 types.Bool   `tfsdk:"can_be_deleted"`
	Description                  types.String `tfsdk:"description"`
	GrantedSpacePermissions      types.Set    `tfsdk:"granted_space_permissions"`
	GrantedSystemPermissions     types.List   `tfsdk:"granted_system_permissions"`
	Name                         types.String `tfsdk:"name"`
	SpacePermissionDescriptions  types.List   `tfsdk:"space_permission_descriptions"`
	SupportedRestrictions        types.List   `tfsdk:"supported_restrictions"`
	SystemPermissionDescriptions types.List   `tfsdk:"system_permission_descriptions"`

	ResourceModel
}

type UserRolesDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	IDs         types.List   `tfsdk:"ids"`
	PartialName types.String `tfsdk:"partial_name"`
	Skip        types.Int64  `tfsdk:"skip"`
	SpaceID     types.String `tfsdk:"space_id"`
	Take        types.Int64  `tfsdk:"take"`
	UserRoles   types.List   `tfsdk:"user_roles"`
}

// UserRoleObjectType is the type of the user_roles elements of the user roles data source.
func UserRoleObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"can_be_deleted":                 types.BoolType,
		"description":                    types.StringType,
		"granted_space_permissions":      types.SetType{ElemType: types.StringType},
		"granted_system_permissions":     types.ListType{ElemType: types.StringType},
		"id":                             types.StringType,
		"name":                           types.StringType,
		"space_permission_descriptions":  types.ListType{ElemType: types.StringType},
		"supported_restrictions":         types.ListType{ElemType: types.StringType},
		"system_permission_descriptions": types.ListType{ElemType: types.StringType},
	}
}

func (u UserRoleSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages user roles in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"can_be_deleted": resourceSchema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"description": GetDescriptionResourceSchema("user role"),
			"granted_space_permissions": resourceSchema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
			},
			"granted_system_permissions": resourceSchema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
			},
			"id":   GetIdResourceSchema(),
			"name": GetNameResourceSchema(true),
			"space_permission_descriptions": resourceSchema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"supported_restrictions": resourceSchema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
			},
			"system_permission_descriptions": resourceSchema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (u UserRoleSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing user roles.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id": datasourceSchema.StringAttribute{
				Description: "An auto-generated identifier that includes the timestamp when this data source was last modified.",
				Computed:    true,
			},
			"ids": GetQueryIDsDatasourceSchema(),
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"skip": GetQuerySkipDatasourceSchema(),
			"space_id": datasourceSchema.StringAttribute{
				Description: "A Space ID to filter by. Will revert what is specified on the provider if not set.",
				Optional:    true,
			},
			"take": GetQueryTakeDatasourceSchema(),
			"user_roles": datasourceSchema.ListAttribute{
				Description: "A list of user roles that match the filter(s).",
				ElementType: types.ObjectType{AttrTypes: UserRoleObjectType()},
				Computed:    true,
			},
		},
	}
}
