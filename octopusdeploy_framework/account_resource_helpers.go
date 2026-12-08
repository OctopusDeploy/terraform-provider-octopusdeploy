package octopusdeploy_framework

import (
	"fmt"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubaccounts"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Helpers for the account resources migrated from the SDK. They map API values to state the way the SDK did, so
// existing state upgrades without a diff.

// flattenAccountOptionalString keeps an optional attribute without a default null when the API returns an empty value
// and the current value is null.
func flattenAccountOptionalString(value string, current types.String) types.String {
	if value == "" && current.IsNull() {
		return types.StringNull()
	}

	return types.StringValue(value)
}

// flattenAccountUUID maps a UUID attribute. The client formats UUIDs in lower case and the configuration may use upper
// case, so a value that only differs in casing keeps the current value.
func flattenAccountUUID(value *uuid.UUID, current types.String) types.String {
	text := ""
	if value != nil {
		text = value.String()
	}
	if !current.IsNull() && !current.IsUnknown() && strings.EqualFold(current.ValueString(), text) {
		return current
	}

	return types.StringValue(text)
}

// flattenAccountAzureEnvironment maps azure_environment. The SDK never sent it to the API, so a configured value only
// produced a diff on every plan; keeping the configured value when the API returns none lets the apply succeed
// instead of failing with an inconsistent result.
func flattenAccountAzureEnvironment(value string, current types.String) types.String {
	if value == "" && !current.IsNull() && !current.IsUnknown() {
		return current
	}

	return types.StringValue(value)
}

// flattenAccountStringList returns the API's list, keeping a configured empty list as empty and anything else that is
// empty as null.
func flattenAccountStringList(values []string, current types.List) types.List {
	if len(values) == 0 {
		if !current.IsNull() && !current.IsUnknown() && len(current.Elements()) == 0 {
			return current
		}

		return types.ListNull(types.StringType)
	}

	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = types.StringValue(v)
	}

	return types.ListValueMust(types.StringType, elements)
}

// flattenAccountStringMap returns the API's map, keeping a configured empty map as empty and anything else that is
// empty as null.
func flattenAccountStringMap(values map[string]string, current types.Map) types.Map {
	if len(values) == 0 {
		if !current.IsNull() && !current.IsUnknown() && len(current.Elements()) == 0 {
			return current
		}

		return types.MapNull(types.StringType)
	}

	elements := make(map[string]attr.Value, len(values))
	for k, v := range values {
		elements[k] = types.StringValue(v)
	}

	return types.MapValueMust(types.StringType, elements)
}

// accountAs returns account as T, the type a resource manages. When the server returns another type, such as when
// importing the ID of a different kind of account, it reports an error naming that type instead.
func accountAs[T accounts.IAccount](account accounts.IAccount, diags *diag.Diagnostics) (T, bool) {
	typed, ok := account.(T)
	if !ok {
		diags.AddError("Unexpected account type", fmt.Sprintf("account %s is a %s account, which this resource does not manage", account.GetID(), account.GetAccountType()))
	}
	return typed, ok
}

// platformHubAccountAs returns account as T, the type a Platform Hub account resource manages. When the server returns
// another type, such as when importing the ID of a different kind of account, it reports an error naming that type
// instead.
func platformHubAccountAs[T platformhubaccounts.IPlatformHubAccount](account platformhubaccounts.IPlatformHubAccount, diags *diag.Diagnostics) (T, bool) {
	typed, ok := account.(T)
	if !ok {
		diags.AddError("Unexpected Platform Hub account type", fmt.Sprintf("Platform Hub account %s is a %s account, which this resource does not manage", account.GetID(), account.GetAccountType()))
	}
	return typed, ok
}
