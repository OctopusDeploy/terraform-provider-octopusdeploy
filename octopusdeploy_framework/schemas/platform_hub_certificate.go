package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PlatformHubCertificateResourceName = "platform_hub_certificate"

type PlatformHubCertificateSchema struct{}

var _ EntitySchema = PlatformHubCertificateSchema{}

type PlatformHubCertificateModel struct {
	Name                     types.String `tfsdk:"name"`
	Slug                     types.String `tfsdk:"slug"`
	Notes                    types.String `tfsdk:"notes"`
	CertificateData          types.String `tfsdk:"certificate_data"`
	Password                 types.String `tfsdk:"password"`
	Archived                 types.String `tfsdk:"archived"`
	CertificateDataFormat    types.String `tfsdk:"certificate_data_format"`
	HasPrivateKey            types.Bool   `tfsdk:"has_private_key"`
	IsExpired                types.Bool   `tfsdk:"is_expired"`
	IssuerCommonName         types.String `tfsdk:"issuer_common_name"`
	IssuerDistinguishedName  types.String `tfsdk:"issuer_distinguished_name"`
	IssuerOrganization       types.String `tfsdk:"issuer_organization"`
	NotAfter                 types.String `tfsdk:"not_after"`
	NotBefore                types.String `tfsdk:"not_before"`
	ReplacedBy               types.String `tfsdk:"replaced_by"`
	SelfSigned               types.Bool   `tfsdk:"self_signed"`
	SerialNumber             types.String `tfsdk:"serial_number"`
	SignatureAlgorithmName   types.String `tfsdk:"signature_algorithm_name"`
	SubjectAlternativeNames  types.List   `tfsdk:"subject_alternative_names"`
	SubjectCommonName        types.String `tfsdk:"subject_common_name"`
	SubjectDistinguishedName types.String `tfsdk:"subject_distinguished_name"`
	SubjectOrganization      types.String `tfsdk:"subject_organization"`
	Thumbprint               types.String `tfsdk:"thumbprint"`
	Version                  types.Int64  `tfsdk:"version"`

	ResourceModel
}

func (c PlatformHubCertificateSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages a Platform Hub certificate in Octopus Deploy. All arguments change in place: a change to the certificate data or password replaces the certificate data and keeps the certificate's ID and slug. Destroying the certificate archives it and then deletes it, together with the archived copies its replaced certificate data left behind.",
		Attributes: map[string]resourceSchema.Attribute{
			"id": GetIdResourceSchema(),
			"name": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The name of this certificate.").
				Build(),
			"slug": util.ResourceString().
				Optional().
				Computed().
				Validators(stringvalidator.LengthAtLeast(1)).
				PlanModifiers(stringplanmodifier.UseStateForUnknown()).
				Description("The unique slug of this certificate. Generated from the name when not set.").
				Build(),
			"notes": util.ResourceString().
				Optional().
				Computed().
				Default("").
				Description("Notes about this certificate.").
				Build(),
			"certificate_data": util.ResourceString().
				Required().
				Sensitive().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The base64-encoded certificate: a PFX (PKCS #12) file, or PEM with the certificate and optionally its private key. Octopus never returns it, so Terraform keeps the configured value. Changing it replaces the certificate data in place: the certificate keeps its ID and slug, and Octopus keeps the previous certificate data as an archived certificate with the same name, a new ID and `replaced_by` set to this certificate's ID. Those archived copies are listed with the archived Platform Hub certificates until this certificate is destroyed.").
				Build(),
			"password": util.ResourceString().
				Optional().
				Sensitive().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The password of a PFX certificate. Octopus never returns it, so Terraform keeps the configured value. Changing it replaces the certificate data in place, like a change to `certificate_data`.").
				Build(),
			"archived":                   platformHubCertificateComputedString("When the certificate was archived, empty while it is active."),
			"certificate_data_format":    platformHubCertificateComputedString("The format of the certificate data: `Der`, `Pem`, `Pkcs12` or `Unknown`."),
			"has_private_key":            platformHubCertificateComputedBool("Whether the certificate includes a private key."),
			"is_expired":                 platformHubCertificateComputedBool("Whether the certificate has expired."),
			"issuer_common_name":         platformHubCertificateComputedString("The common name of the issuer."),
			"issuer_distinguished_name":  platformHubCertificateComputedString("The distinguished name of the issuer."),
			"issuer_organization":        platformHubCertificateComputedString("The organization of the issuer."),
			"not_after":                  platformHubCertificateComputedString("The date and time the certificate stops being valid."),
			"not_before":                 platformHubCertificateComputedString("The date and time the certificate becomes valid."),
			"replaced_by":                platformHubCertificateComputedString("The ID of the certificate that replaced this one."),
			"self_signed":                platformHubCertificateComputedBool("Whether the certificate is self-signed."),
			"serial_number":              platformHubCertificateComputedString("The serial number of the certificate."),
			"signature_algorithm_name":   platformHubCertificateComputedString("The name of the signature algorithm."),
			"subject_alternative_names":  platformHubCertificateComputedStringList("The subject alternative names of the certificate."),
			"subject_common_name":        platformHubCertificateComputedString("The common name of the subject."),
			"subject_distinguished_name": platformHubCertificateComputedString("The distinguished name of the subject."),
			"subject_organization":       platformHubCertificateComputedString("The organization of the subject."),
			"thumbprint":                 platformHubCertificateComputedString("The thumbprint of the certificate."),
			"version": util.ResourceInt64().
				Computed().
				PlanModifiers(int64planmodifier.UseStateForUnknown()).
				Description("The X.509 version of the certificate.").
				Build(),
		},
	}
}

func (c PlatformHubCertificateSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

// The certificate details only change when the certificate data or password does, so their planned values come from
// state. ModifyPlan marks them unknown when those change.
func platformHubCertificateComputedString(description string) resourceSchema.StringAttribute {
	return util.ResourceString().
		Computed().
		PlanModifiers(stringplanmodifier.UseStateForUnknown()).
		Description(description).
		Build()
}

func platformHubCertificateComputedBool(description string) resourceSchema.BoolAttribute {
	return util.ResourceBool().
		Computed().
		PlanModifiers(boolplanmodifier.UseStateForUnknown()).
		Description(description).
		Build()
}

func platformHubCertificateComputedStringList(description string) resourceSchema.ListAttribute {
	return util.ResourceList(types.StringType).
		Computed().
		PlanModifiers(listplanmodifier.UseStateForUnknown()).
		Description(description).
		Build()
}
