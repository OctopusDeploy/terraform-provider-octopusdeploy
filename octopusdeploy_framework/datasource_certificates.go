package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/certificates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type certificatesDataSource struct {
	*Config
}

func NewCertificatesDataSource() datasource.DataSource {
	return &certificatesDataSource{}
}

func (*certificatesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("certificates")
}

func (*certificatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.CertificatesSchema{}.GetDatasourceSchema()
}

func (d *certificatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *certificatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.CertificatesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := certificates.CertificatesQuery{
		Archived:    data.Archived.ValueString(),
		FirstResult: data.FirstResult.ValueString(),
		IDs:         util.GetIds(data.IDs),
		OrderBy:     data.OrderBy.ValueString(),
		PartialName: data.PartialName.ValueString(),
		Search:      data.Search.ValueString(),
		Skip:        util.GetNumber(data.Skip),
		Take:        util.GetNumber(data.Take),
		Tenant:      data.Tenant.ValueString(),
	}

	util.DatasourceReading(ctx, "certificates", query)

	existingCertificates, err := certificates.Get(d.Client, data.SpaceID.ValueString(), query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load certificates", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "certificates", len(existingCertificates.Items))

	elementType := types.ObjectType{AttrTypes: schemas.CertificatesCertificateObjectType()}
	elements := make([]attr.Value, 0, len(existingCertificates.Items))
	for _, certificate := range existingCertificates.Items {
		// certificate_data and password are never read back, and the SDK data source left space_id out too; it stored
		// "" for all three.
		element, diags := types.ObjectValue(elementType.AttrTypes, map[string]attr.Value{
			"archived":                          types.StringValue(certificate.Archived),
			"certificate_data":                  types.StringValue(""),
			"certificate_data_format":           types.StringValue(certificate.CertificateDataFormat),
			"environments":                      stringList(certificate.EnvironmentIDs),
			"has_private_key":                   types.BoolValue(certificate.HasPrivateKey),
			"id":                                types.StringValue(certificate.GetID()),
			"is_expired":                        types.BoolValue(certificate.IsExpired),
			"issuer_common_name":                types.StringValue(certificate.IssuerCommonName),
			"issuer_distinguished_name":         types.StringValue(certificate.IssuerDistinguishedName),
			"issuer_organization":               types.StringValue(certificate.IssuerOrganization),
			"name":                              types.StringValue(certificate.Name),
			"not_after":                         types.StringValue(certificate.NotAfter),
			"not_before":                        types.StringValue(certificate.NotBefore),
			"notes":                             types.StringValue(certificate.Notes),
			"password":                          types.StringValue(""),
			"replaced_by":                       types.StringValue(certificate.ReplacedBy),
			"self_signed":                       types.BoolValue(certificate.SelfSigned),
			"serial_number":                     types.StringValue(certificate.SerialNumber),
			"signature_algorithm_name":          types.StringValue(certificate.SignatureAlgorithmName),
			"space_id":                          types.StringValue(""),
			"subject_alternative_names":         stringList(certificate.SubjectAlternativeNames),
			"subject_common_name":               types.StringValue(certificate.SubjectCommonName),
			"subject_distinguished_name":        types.StringValue(certificate.SubjectDistinguishedName),
			"subject_organization":              types.StringValue(certificate.SubjectOrganization),
			"tenant_tags":                       stringList(certificate.TenantTags),
			"tenanted_deployment_participation": types.StringValue(string(certificate.TenantedDeploymentMode)),
			"tenants":                           stringList(certificate.TenantIDs),
			"thumbprint":                        types.StringValue(certificate.Thumbprint),
			"version":                           types.Int64Value(int64(certificate.Version)),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elements = append(elements, element)
	}

	certificatesValue, diags := types.ListValue(elementType, elements)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Certificates = certificatesValue
	data.ID = types.StringValue("Certificates " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
