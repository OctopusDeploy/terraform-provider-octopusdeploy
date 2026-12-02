package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Release 1.22.1 panics in octopusdeploy_machine whenever it finds a machine, so the test looks up a name that matches
// none and compares the (null) result. name is left out: 1.22.1 returned a null object, name included, which Terraform
// does not accept from a Framework provider, so name now keeps the configured value.
func TestMachineDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_machine" "missing" {
			name = "missing %s"
		}

		resource "terraform_data" "machine" {
			input = { for key, value in data.octopusdeploy_machine.missing : key => value if key != "name" }
		}`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck: func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
