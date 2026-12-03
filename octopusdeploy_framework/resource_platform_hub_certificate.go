package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/certificates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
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
var _ resource.ResourceWithModifyPlan = &platformHubCertificateResource{}

// deletePlatformHubCertificate deletes an archived Platform Hub certificate. Tests replace it.
var deletePlatformHubCertificate = deleteArchivedPlatformHubCertificate

// maxPlatformHubCertificateDeletes bounds the deletes of one certificate: one per archived copy plus the last one.
const maxPlatformHubCertificateDeletes = 1000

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

// ModifyPlan marks the certificate details unknown when the certificate data or password changes, since replacing the
// certificate data changes them.
func (r *platformHubCertificateResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}

	var plan, state schemas.PlatformHubCertificateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !platformHubCertificateReplaced(plan, state) {
		return
	}

	plan.CertificateDataFormat = types.StringUnknown()
	plan.HasPrivateKey = types.BoolUnknown()
	plan.IsExpired = types.BoolUnknown()
	plan.IssuerCommonName = types.StringUnknown()
	plan.IssuerDistinguishedName = types.StringUnknown()
	plan.IssuerOrganization = types.StringUnknown()
	plan.NotAfter = types.StringUnknown()
	plan.NotBefore = types.StringUnknown()
	plan.SelfSigned = types.BoolUnknown()
	plan.SerialNumber = types.StringUnknown()
	plan.SignatureAlgorithmName = types.StringUnknown()
	plan.SubjectAlternativeNames = types.ListUnknown(types.StringType)
	plan.SubjectCommonName = types.StringUnknown()
	plan.SubjectDistinguishedName = types.StringUnknown()
	plan.SubjectOrganization = types.StringUnknown()
	plan.Thumbprint = types.StringUnknown()
	plan.Version = types.Int64Unknown()
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func platformHubCertificateReplaced(plan, state schemas.PlatformHubCertificateModel) bool {
	return !plan.CertificateData.Equal(state.CertificateData) || !plan.Password.Equal(state.Password)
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

	id := state.ID.ValueString()

	// The certificate data and password go to the replace endpoint. The certificate keeps its ID and slug, and the
	// server keeps the previous certificate data as a new archived certificate.
	if platformHubCertificateReplaced(plan, state) {
		tflog.Debug(ctx, "Replacing Platform Hub certificate data", map[string]interface{}{"id": id})
		replacement := certificates.NewReplacementCertificate(plan.CertificateData.ValueString(), plan.Password.ValueString())
		if _, err := platformhubcertificates.Replace(r.Client, id, replacement); err != nil {
			resp.Diagnostics.AddError("Error replacing Platform Hub certificate data", err.Error())
			return
		}
	}

	certificate, err := platformhubcertificates.GetByID(r.Client, id)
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

// deleteArchivedPlatformHubCertificate deletes an archived certificate. Deleting a certificate whose data was replaced
// restores the previous certificate data under the same ID, and removes that archived copy, so it deletes until the
// certificate is gone.
func deleteArchivedPlatformHubCertificate(client newclient.Client, id string) error {
	for i := 0; i < maxPlatformHubCertificateDeletes; i++ {
		if err := platformhubcertificates.Delete(client, id); err != nil {
			if isNotFound(err) {
				return nil
			}
			return err
		}
		if _, err := platformhubcertificates.GetByID(client, id); err != nil {
			if isNotFound(err) {
				return nil
			}
			return err
		}
	}
	return fmt.Errorf("the certificate %s still exists after %d deletes", id, maxPlatformHubCertificateDeletes)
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
