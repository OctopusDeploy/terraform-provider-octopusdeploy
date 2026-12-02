package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CertificatesSchema struct{}

var _ EntitySchema = CertificatesSchema{}

type CertificatesDataSourceModel struct {
	Archived     types.String `tfsdk:"archived"`
	Certificates types.List   `tfsdk:"certificates"`
	FirstResult  types.String `tfsdk:"first_result"`
	ID           types.String `tfsdk:"id"`
	IDs          types.List   `tfsdk:"ids"`
	OrderBy      types.String `tfsdk:"order_by"`
	PartialName  types.String `tfsdk:"partial_name"`
	Search       types.String `tfsdk:"search"`
	Skip         types.Int64  `tfsdk:"skip"`
	SpaceID      types.String `tfsdk:"space_id"`
	Take         types.Int64  `tfsdk:"take"`
	Tenant       types.String `tfsdk:"tenant"`
}

// CertificatesCertificateObjectType is the type of the certificates elements of the certificates data source.
func CertificatesCertificateObjectType() map[string]attr.Type {
	stringList := types.ListType{ElemType: types.StringType}
	return map[string]attr.Type{
		"archived":                          types.StringType,
		"certificate_data":                  types.StringType,
		"certificate_data_format":           types.StringType,
		"environments":                      stringList,
		"has_private_key":                   types.BoolType,
		"id":                                types.StringType,
		"is_expired":                        types.BoolType,
		"issuer_common_name":                types.StringType,
		"issuer_distinguished_name":         types.StringType,
		"issuer_organization":               types.StringType,
		"name":                              types.StringType,
		"not_after":                         types.StringType,
		"not_before":                        types.StringType,
		"notes":                             types.StringType,
		"password":                          types.StringType,
		"replaced_by":                       types.StringType,
		"self_signed":                       types.BoolType,
		"serial_number":                     types.StringType,
		"signature_algorithm_name":          types.StringType,
		"space_id":                          types.StringType,
		"subject_alternative_names":         stringList,
		"subject_common_name":               types.StringType,
		"subject_distinguished_name":        types.StringType,
		"subject_organization":              types.StringType,
		"tenant_tags":                       stringList,
		"tenanted_deployment_participation": types.StringType,
		"tenants":                           stringList,
		"thumbprint":                        types.StringType,
		"version":                           types.Int64Type,
	}
}

func (c CertificatesSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing certificates.",
		Attributes: map[string]datasourceSchema.Attribute{
			"archived": datasourceSchema.StringAttribute{
				Description: "A filter to search for resources that have been archived.",
				Optional:    true,
			},
			"certificates": datasourceSchema.ListAttribute{
				Description: "A list of certificates that match the filter(s).",
				ElementType: types.ObjectType{AttrTypes: CertificatesCertificateObjectType()},
				Computed:    true,
			},
			"first_result": datasourceSchema.StringAttribute{
				Description: "A filter to define the first result.",
				Optional:    true,
			},
			"id": datasourceSchema.StringAttribute{
				Description: "An auto-generated identifier that includes the timestamp when this data source was last modified.",
				Computed:    true,
			},
			"ids": GetQueryIDsDatasourceSchema(),
			"order_by": datasourceSchema.StringAttribute{
				Description: "A filter used to order the search results.",
				Optional:    true,
			},
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"search": datasourceSchema.StringAttribute{
				Description: "A filter of terms used the search operation.",
				Optional:    true,
			},
			"skip": GetQuerySkipDatasourceSchema(),
			"space_id": datasourceSchema.StringAttribute{
				Description: "The space ID associated with this resource.",
				Optional:    true,
				Computed:    true,
			},
			"take": GetQueryTakeDatasourceSchema(),
			"tenant": datasourceSchema.StringAttribute{
				Description: "A filter to search by a tenant ID.",
				Optional:    true,
			},
		},
	}
}

func (c CertificatesSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{}
}
