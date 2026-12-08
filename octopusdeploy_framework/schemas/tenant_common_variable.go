package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

const (
	TenantCommonVariableResourceDescription = "Tenant Common Variable"
	TenantCommonVariableResourceName        = "tenant_common_variable"
)

func GetTenantCommonVariableResourceSchema() schema.Schema {
	return schema.Schema{
		Description: "Manages a tenant common variable in Octopus Deploy.",
		Attributes: map[string]schema.Attribute{
			"id":                      GetIdResourceSchema(),
			"space_id":                GetSpaceIdResourceSchema(TenantCommonVariableResourceDescription),
			"tenant_id":               requiresReplace(GetRequiredStringResourceSchema("The ID of the tenant.")),
			"library_variable_set_id": requiresReplace(GetRequiredStringResourceSchema("The ID of the library variable set.")),
			"template_id":             requiresReplace(GetRequiredStringResourceSchema("The ID of the variable template.")),
			"value": schema.StringAttribute{
				Optional:    true,
				Description: "The value of the variable.",
				Sensitive:   true,
			},
		},
		Blocks: map[string]schema.Block{
			"scope": schema.ListNestedBlock{
				Description: "Sets the scope of the variable.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"environment_ids": getEnvironmentsResourceSchema("A set of environment IDs to scope this variable to."),
					},
				},
			},
		},
	}
}

// requiresReplace replaces the variable when the string attribute changes. The variable is found by these IDs, so
// an in-place change would leave the old value behind.
func requiresReplace(attribute schema.StringAttribute) schema.StringAttribute {
	attribute.PlanModifiers = append(attribute.PlanModifiers, stringplanmodifier.RequiresReplace())
	return attribute
}
