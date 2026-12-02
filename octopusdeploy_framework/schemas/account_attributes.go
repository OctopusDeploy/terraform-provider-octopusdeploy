package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Attributes shared by the account resources that were migrated from the SDK. Descriptions, flags and validation
// match the SDK schema helpers they replace, so the schema and docs do not change for customers.

func getAccountDescriptionResourceSchema(description string) schema.Attribute {
	return schema.StringAttribute{
		Description: description,
		Optional:    true,
	}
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
