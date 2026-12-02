package schemas

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas/planmodifiers"
)

// Attributes shared by the account resources that were migrated from the SDK. Descriptions, flags and validation
// match the SDK schema helpers they replace, so the schema and docs do not change for customers.

// getAccountOptionalStringResourceSchema stores "" when unset, as the SDK did.
func getAccountOptionalStringResourceSchema(description string, validators ...validator.String) schema.Attribute {
	return schema.StringAttribute{
		Description: description,
		Optional:    true,
		Computed:    true,
		Default:     stringdefault.StaticString(""),
		Validators:  validators,
	}
}

func getAccountDescriptionResourceSchema(description string) schema.Attribute {
	return getAccountOptionalStringResourceSchema(description)
}

// getAccountImplicitIdResourceSchema keeps the description of the id attribute that the SDK added to resources whose
// schema did not declare one.
func getAccountImplicitIdResourceSchema() schema.Attribute {
	return schema.StringAttribute{
		Description: "The ID of this resource.",
		Computed:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// getAccountSpaceIdResourceSchema keeps the SDK behaviour: optional, computed, and changing it replaces the account.
func getAccountSpaceIdResourceSchema() schema.Attribute {
	return schema.StringAttribute{
		Description: "The space ID associated with this resource.",
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
			stringplanmodifier.RequiresReplace(),
		},
	}
}

func getAccountComputedStringListResourceSchema(description string) schema.Attribute {
	return schema.ListAttribute{
		Description: description,
		ElementType: types.StringType,
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.List{
			listplanmodifier.UseStateForUnknown(),
		},
	}
}

func getAccountEnvironmentsResourceSchema() schema.Attribute {
	return getAccountComputedStringListResourceSchema("A list of environment IDs associated with this resource.")
}

func getAccountTenantsResourceSchema() schema.Attribute {
	return getAccountComputedStringListResourceSchema("A list of tenant IDs associated with this resource.")
}

func getAccountTenantTagsResourceSchema() schema.Attribute {
	return getAccountComputedStringListResourceSchema("A list of tenant tags associated with this resource.")
}

func getAccountTenantedDeploymentParticipationResourceSchema() schema.Attribute {
	return schema.StringAttribute{
		Description: "The tenanted deployment mode of the resource. Valid account types are `Untenanted`, `TenantedOrUntenanted`, or `Tenanted`.",
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
		Validators: []validator.String{
			stringvalidator.OneOf("Untenanted", "TenantedOrUntenanted", "Tenanted"),
		},
	}
}

func getAccountRequiredSensitiveResourceSchema(description string) schema.Attribute {
	return schema.StringAttribute{
		Description: description,
		Required:    true,
		Sensitive:   true,
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}
}

func getAccountAzureEnvironmentResourceSchema() schema.Attribute {
	return schema.StringAttribute{
		Description: "The Azure environment associated with this resource. Valid Azure environments are `AzureCloud`, `AzureChinaCloud`, `AzureGermanCloud`, or `AzureUSGovernment`.",
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
		Validators: []validator.String{
			stringvalidator.OneOf("AzureCloud", "AzureChinaCloud", "AzureGermanCloud", "AzureUSGovernment"),
		},
	}
}

func getAccountRequiredUUIDResourceSchema(description string) schema.Attribute {
	return schema.StringAttribute{
		Description: description,
		Required:    true,
		Validators:  []validator.String{accountUUIDValidator()},
	}
}

func getAccountApplicationIdResourceSchema() schema.Attribute {
	return getAccountRequiredUUIDResourceSchema("The application ID of this resource.")
}

func getAccountSubscriptionIdResourceSchema() schema.Attribute {
	return getAccountRequiredUUIDResourceSchema("The subscription ID of this resource.")
}

func getAccountTenantIdResourceSchema() schema.Attribute {
	return getAccountRequiredUUIDResourceSchema("The tenant ID of this resource.")
}

func getAccountAuthenticationEndpointResourceSchema() schema.Attribute {
	return getAccountOptionalStringResourceSchema("The authentication endpoint URI for this resource.", httpsURLValidator{})
}

func getAccountResourceManagerEndpointResourceSchema() schema.Attribute {
	return getAccountOptionalStringResourceSchema("The resource manager endpoint URI for this resource.", httpsURLValidator{})
}

const (
	AccountSubjectKeysDescriptionExecution   = "Keys to include in a deployment or runbook. Valid options are `space`, `environment`, `project`, `tenant`, `runbook`, `account`, `type`"
	AccountSubjectKeysDescriptionHealth      = "Keys to include in a health check. Valid options are `space`, `account`, `target`, `type`"
	AccountSubjectKeysDescriptionAccountTest = "Keys to include in an account test. Valid options are: `space`, `account`, `type`"
)

func getAccountSubjectKeysResourceSchema(description string) schema.Attribute {
	return schema.ListAttribute{
		Description:   description,
		ElementType:   types.StringType,
		Optional:      true,
		Computed:      true,
		PlanModifiers: []planmodifier.List{planmodifiers.NullOrEmptyList()},
	}
}

func getAccountOidcAudienceResourceSchema() schema.Attribute {
	return schema.StringAttribute{
		Description: "Federated credentials audience, this value is used to establish a connection between external workload identities and Microsoft Entra ID.",
		Optional:    true,
	}
}

// accountUUIDValidator accepts the same canonical form as the SDK's validation.IsUUID.
func accountUUIDValidator() validator.String {
	return stringvalidator.RegexMatches(
		regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`),
		"must be a valid UUID",
	)
}

// httpsURLValidator matches the SDK's validation.IsURLWithHTTPS: a non-empty URL with a host and the https scheme.
type httpsURLValidator struct{}

func (v httpsURLValidator) Description(context.Context) string {
	return "value must be a URL with the https scheme"
}

func (v httpsURLValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v httpsURLValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	if value == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s not to be empty", req.Path))
		return
	}

	u, err := url.Parse(value)
	if err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s to be a valid url, got %v: %+v", req.Path, value, err))
		return
	}

	if u.Host == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s to have a host, got %v", req.Path, value))
		return
	}

	if u.Scheme != "https" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s to have a url with schema of: %q, got %v", req.Path, "https", value))
	}
}
