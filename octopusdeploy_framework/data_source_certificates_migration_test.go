package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Feeds the data source's attributes into terraform_data, which plans a change if any of them differ after upgrading.
// The id holds a timestamp that changes on every read, so it is left out.
func TestCertificatesDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_environment" "environment" {
  name = "%[1]s"
}

resource "octopusdeploy_certificate" "certificate" {
  name             = "%[1]s"
  certificate_data = "%[3]s"
  password         = "unused"
  notes            = "Certificate %[1]s"
  environments     = [octopusdeploy_environment.environment.id]
}

data "octopusdeploy_certificates" "certificates" {
  archived     = "false"
  ids          = [octopusdeploy_certificate.certificate.id]
  order_by     = "Name"
  partial_name = octopusdeploy_certificate.certificate.name
  search       = octopusdeploy_certificate.certificate.name
  skip         = 0
  take         = 10
  space_id     = "%[2]s"
}

resource "terraform_data" "certificates" {
  input = {
    archived     = data.octopusdeploy_certificates.certificates.archived
    first_result = data.octopusdeploy_certificates.certificates.first_result
    ids          = data.octopusdeploy_certificates.certificates.ids
    order_by     = data.octopusdeploy_certificates.certificates.order_by
    partial_name = data.octopusdeploy_certificates.certificates.partial_name
    search       = data.octopusdeploy_certificates.certificates.search
    skip         = data.octopusdeploy_certificates.certificates.skip
    take         = data.octopusdeploy_certificates.certificates.take
    tenant       = data.octopusdeploy_certificates.certificates.tenant
    space_id     = data.octopusdeploy_certificates.certificates.space_id
    certificates = data.octopusdeploy_certificates.certificates.certificates
  }
}`, name, space.ID, testCertificateData)

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check:             resource.TestCheckResourceAttr("data.octopusdeploy_certificates.certificates", "certificates.#", "1"),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_certificates.certificates", "certificates.#", "1"),
					resource.TestCheckResourceAttr("data.octopusdeploy_certificates.certificates", "certificates.0.environments.#", "1"),
				),
			},
		},
	})
}
