package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubcertificates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.ResourceWithImportState = &platformHubCertificateResource{}

// deletePlatformHubCertificate deletes an archived Platform Hub certificate. Tests replace it.
var deletePlatformHubCertificate = platformhubcertificates.Delete

type platformHubCertificateResource struct {
	*Config
}

func NewPlatformHubCertificateResource() resource.Resource {
	return &platformHubCertificateResource{}
}

func (r *platformHubCertificateResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubCertificateResourceName)
}

func (r *platformHubCertificateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubCertificateSchema{}.GetResourceSchema()
}

func (r *platformHubCertificateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubCertificateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *platformHubCertificateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubCertificateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating Platform Hub certificate", map[string]interface{}{"name": plan.Name.ValueString()})

	certificate := platformhubcertificates.NewPlatformHubCertificate(
		plan.Name.ValueString(),
		core.NewSensitiveValue(plan.CertificateData.ValueString()),
		platformHubSensitiveValue(plan.Password),
	)
	certificate.Notes = plan.Notes.ValueString()
	certificate.Slug = plan.Slug.ValueString()

	created, err := platformhubcertificates.Add(r.Client, certificate)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub certificate", err.Error())
		return
	}

	flattenPlatformHubCertificate(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubCertificateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubCertificateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	certificate, err := platformhubcertificates.GetByID(r.Client, state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "platform hub certificate"); err != nil {
			resp.Diagnostics.AddError("Error reading Platform Hub certificate", err.Error())
		}
		return
	}

	flattenPlatformHubCertificate(certificate, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubCertificateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubCertificateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only the name, slug and notes can change here: the other arguments replace the certificate.
	certificate, err := platformhubcertificates.GetByID(r.Client, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading Platform Hub certificate", err.Error())
		return
	}
	certificate.Name = plan.Name.ValueString()
	certificate.Notes = plan.Notes.ValueString()
	certificate.Slug = plan.Slug.ValueString()

	updated, err := platformhubcertificates.Update(r.Client, certificate)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub certificate", err.Error())
		return
	}

	flattenPlatformHubCertificate(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete archives the certificate, since the server only deletes archived certificates, and then deletes it.
func (r *platformHubCertificateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubCertificateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	certificate, err := platformhubcertificates.GetByID(r.Client, id)
	if err != nil {
		if isNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error reading Platform Hub certificate", err.Error())
		return
	}

	if certificate.Archived == "" {
		if err := platformhubcertificates.Archive(r.Client, id); err != nil {
			resp.Diagnostics.AddError("Error archiving Platform Hub certificate", err.Error())
			return
		}
	}

	if err := deletePlatformHubCertificate(r.Client, id); err != nil {
		resp.Diagnostics.AddError("Error deleting Platform Hub certificate", "The certificate was archived but could not be deleted: "+err.Error())
	}
}

func flattenPlatformHubCertificate(certificate *platformhubcertificates.PlatformHubCertificate, model *schemas.PlatformHubCertificateModel) {
	model.ID = types.StringValue(certificate.GetID())
	model.Name = types.StringValue(certificate.Name)
	model.Slug = types.StringValue(certificate.Slug)
	model.Notes = types.StringValue(certificate.Notes)
	model.Archived = types.StringValue(certificate.Archived)
	model.CertificateDataFormat = types.StringValue(certificate.CertificateDataFormat)
	model.HasPrivateKey = types.BoolValue(certificate.HasPrivateKey)
	model.IsExpired = types.BoolValue(certificate.IsExpired)
	model.IssuerCommonName = types.StringValue(certificate.IssuerCommonName)
	model.IssuerDistinguishedName = types.StringValue(certificate.IssuerDistinguishedName)
	model.IssuerOrganization = types.StringValue(certificate.IssuerOrganization)
	model.NotAfter = types.StringValue(certificate.NotAfter)
	model.NotBefore = types.StringValue(certificate.NotBefore)
	model.ReplacedBy = types.StringValue(certificate.ReplacedBy)
	model.SelfSigned = types.BoolValue(certificate.SelfSigned)
	model.SerialNumber = types.StringValue(certificate.SerialNumber)
	model.SignatureAlgorithmName = types.StringValue(certificate.SignatureAlgorithmName)
	model.SubjectAlternativeNames = util.FlattenStringList(certificate.SubjectAlternativeNames)
	model.SubjectCommonName = types.StringValue(certificate.SubjectCommonName)
	model.SubjectDistinguishedName = types.StringValue(certificate.SubjectDistinguishedName)
	model.SubjectOrganization = types.StringValue(certificate.SubjectOrganization)
	model.Thumbprint = types.StringValue(certificate.Thumbprint)
	model.Version = types.Int64Value(int64(certificate.Version))
	// The server never returns the certificate data or password, so they keep their configured values.
}

// platformHubSensitiveValue sends a configured secret. A null value sends nothing, which clears the secret on update.
func platformHubSensitiveValue(value types.String) *core.SensitiveValue {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}
	return core.NewSensitiveValue(value.ValueString())
}
