package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	TenantProjectVariableResourceDescription = "Tenant Project Variable"
	TenantProjectVariableResourceName        = "tenant_project_variable"
)

type TenantProjectVariableSchema struct{}

var _ EntitySchema = TenantProjectVariableSchema{}

func (t TenantProjectVariableSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing tenants.",
		Attributes: map[string]datasourceSchema.Attribute{
			"tenant_ids":      GetQueryIDsDatasourceSchema(),
			"project_ids":     GetQueryIDsDatasourceSchema(),
			"environment_ids": GetQueryIDsDatasourceSchema(),
			"space_id":        GetSpaceIdDatasourceSchema("tenant projects", false),
			"tenant_projects": datasourceSchema.ListNestedAttribute{
				Computed:    true,
				Optional:    false,
				Description: "A list of related tenants, projects and environments that match the filter(s).",
				NestedObject: datasourceSchema.NestedAttributeObject{
					Attributes: map[string]datasourceSchema.Attribute{
						"id": GetIdDatasourceSchema(true),
						"tenant_id": datasourceSchema.StringAttribute{
							Description: "The tenant ID associated with this tenant.",
							Computed:    true,
						},
						"project_id": datasourceSchema.StringAttribute{
							Description: "The project ID associated with this tenant.",
							Computed:    true,
						},
						"environment_ids": datasourceSchema.ListAttribute{
							Description: "The environment IDs associated with this tenant.",
							ElementType: types.StringType,
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (t TenantProjectVariableSchema) GetResourceSchema() schema.Schema {
	return schema.Schema{
		Description: "Manages a tenant project variable in Octopus Deploy.",
		Attributes: map[string]schema.Attribute{
			"id": GetIdResourceSchema(),
			"space_id": util.ResourceString().
				Optional().
				Computed().
				Description("The space ID associated with this Tenant Project Variable.").
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Build(),
			"tenant_id": util.ResourceString().
				Required().
				Description("The ID of the tenant.").
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Build(),
			"project_id": util.ResourceString().
				Required().
				Description("The ID of the project.").
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Build(),
			"environment_id": util.ResourceString().
				Optional().
				Description("The ID of the environment. Use scope block for V2 API with multiple environments.").
				Build(),
			"template_id": util.ResourceString().
				Required().
				Description("The ID of the variable template.").
				PlanModifiers(stringplanmodifier.RequiresReplace()).
				Build(),
			"value": util.ResourceString().
				Optional().
				Sensitive().
				Description("The value of the variable.").
				Build(),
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
