package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/userroles"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userRolesDataSource struct {
	*Config
}

func NewUserRolesDataSource() datasource.DataSource {
	return &userRolesDataSource{}
}

func (*userRolesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("user_roles")
}

func (*userRolesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.UserRoleSchema{}.GetDatasourceSchema()
}

func (d *userRolesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *userRolesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.UserRolesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := userroles.UserRolesQuery{
		IDs:         util.GetIds(data.IDs),
		PartialName: data.PartialName.ValueString(),
		Skip:        util.GetNumber(data.Skip),
		Take:        util.GetNumber(data.Take),
	}

	util.DatasourceReading(ctx, "user roles", query)

	existingUserRoles, err := userroles.Get(d.Client, data.SpaceID.ValueString(), query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load user roles", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "user roles", len(existingUserRoles.Items))

	elementType := types.ObjectType{AttrTypes: schemas.UserRoleObjectType()}
	elements := make([]attr.Value, 0, len(existingUserRoles.Items))
	for _, userRole := range existingUserRoles.Items {
		element, diags := types.ObjectValue(elementType.AttrTypes, map[string]attr.Value{
			"can_be_deleted":                 types.BoolValue(userRole.CanBeDeleted),
			"description":                    types.StringValue(userRole.Description),
			"granted_space_permissions":      types.SetValueMust(types.StringType, toStringValues(userRole.GrantedSpacePermissions)),
			"granted_system_permissions":     stringList(userRole.GrantedSystemPermissions),
			"id":                             types.StringValue(userRole.GetID()),
			"name":                           types.StringValue(userRole.Name),
			"space_permission_descriptions":  stringList(userRole.SpacePermissionDescriptions),
			"supported_restrictions":         stringList(userRole.SupportedRestrictions),
			"system_permission_descriptions": stringList(userRole.SystemPermissionDescriptions),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elements = append(elements, element)
	}

	userRoles, diags := types.ListValue(elementType, elements)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.UserRoles = userRoles
	data.ID = types.StringValue("UserRoles " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
