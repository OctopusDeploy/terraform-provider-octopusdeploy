package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

const SshKeyGitCredentialResourceName = "ssh_key_git_credential"

type SshKeyGitCredentialSchema struct{}

var _ EntitySchema = SshKeyGitCredentialSchema{}

func (s SshKeyGitCredentialSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "Manages a Git credential that uses an SSH key in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id":          GetIdResourceSchema(),
			"space_id":    util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Description("The space ID associated with this Git Credential.").Build(),
			"name":        util.ResourceString().Required().Description("The name of this Git Credential.").Build(),
			"description": util.ResourceString().Optional().Computed().Default("").Description("The description of this Git Credential.").Build(),
			"username": util.ResourceString().
				Optional().
				Description("The username for the Git credential.").
				Validators(stringvalidator.LengthAtLeast(1)).
				Build(),
			"private_key": util.ResourceString().
				Required().
				Sensitive().
				Description("The private key for the Git credential, in PEM or OpenSSH format.").
				Validators(stringvalidator.LengthAtLeast(1)).
				Build(),
			"passphrase": util.ResourceString().
				Optional().
				Sensitive().
				Description("The passphrase for an encrypted private key.").
				Validators(stringvalidator.LengthAtLeast(1)).
				Build(),
			"key_name": util.ResourceString().
				Optional().
				Description("The name of the SSH key.").
				Validators(stringvalidator.LengthAtLeast(1)).
				Build(),
			"repository_restrictions": gitCredentialRepositoryRestrictionAttribute(),
		},
	}
}

func (s SshKeyGitCredentialSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}
