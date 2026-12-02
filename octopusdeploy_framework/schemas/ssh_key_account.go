package schemas

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SSHKeyAccountSchema struct{}

var _ EntitySchema = SSHKeyAccountSchema{}

type SSHKeyAccountResourceModel struct {
	Description                     types.String `tfsdk:"description"`
	Environments                    types.List   `tfsdk:"environments"`
	Name                            types.String `tfsdk:"name"`
	PrivateKeyFile                  types.String `tfsdk:"private_key_file"`
	PrivateKeyPassphrase            types.String `tfsdk:"private_key_passphrase"`
	SpaceID                         types.String `tfsdk:"space_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`
	Username                        types.String `tfsdk:"username"`

	ResourceModel
}

func (s SSHKeyAccountSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages SSH key accounts in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"description":  getAccountDescriptionResourceSchema("The description of this SSH key account."),
			"environments": getAccountEnvironmentsResourceSchema(),
			"id":           GetIdResourceSchema(),
			"name":         GetNameResourceSchema(true),
			"private_key_file": resourceSchema.StringAttribute{
				Required:  true,
				Sensitive: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private_key_passphrase": resourceSchema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				Validators: []validator.String{
					sshPassphraseLooksLikeFileValidator{},
				},
			},
			"space_id":                          getAccountSpaceIdResourceSchema(),
			"tenanted_deployment_participation": getAccountTenantedDeploymentParticipationResourceSchema(),
			"tenants":                           getAccountTenantsResourceSchema(),
			"tenant_tags":                       getAccountTenantTagsResourceSchema(),
			"username":                          getAccountRequiredSensitiveResourceSchema("The username associated with this resource."),
		},
	}
}

func (s SSHKeyAccountSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

// sshPassphraseLooksLikeFileValidator warns when the passphrase looks like a base64 encoded certificate, which was a
// workaround for an old provider bug.
type sshPassphraseLooksLikeFileValidator struct{}

func (v sshPassphraseLooksLikeFileValidator) Description(context.Context) string {
	return "warns when the value looks like a certificate file"
}

func (v sshPassphraseLooksLikeFileValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v sshPassphraseLooksLikeFileValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	// Certificates often start with "---BEGIN". If we can detect that, the chances are the user was setting this
	// value to work around the bug.
	if strings.HasPrefix(req.ConfigValue.ValueString(), "LS0tLS1CRUdJTi") {
		resp.Diagnostics.AddAttributeWarning(
			req.Path,
			"Certificate value used in \"private_key_passphrase\"",
			`The "private_key_passphrase" appears to be a certificate file.
This may be due to a previous bug with the provider which has been fixed (https://github.com/OctopusDeployLabs/terraform-provider-octopusdeploy/issues/343).
It is advised that you instead set this value on "private_key_file" and leave the passphrase "private_key_passphrase" field blank if none apply.

This warning can be ignored if the passphrase value is expected`,
		)
	}
}
