package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccGenericOidcAccountTenantsAndClaims(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_generic_oidc_account." + localName

	config := func(attributes string) string {
		return testAccTenantScopingDependencies(space) + fmt.Sprintf(`
			resource "octopusdeploy_generic_oidc_account" "%s" {
				name                   = "Generic OIDC"
				audience               = "api://default"
				execution_subject_keys = ["space"]
				%s
			}`, localName, attributes)
	}
	checkOnServer := func(mode string, tenantCount int, tags []string, claims map[string]string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			account, err := accounts.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			oidc, ok := account.(*accounts.GenericOIDCAccount)
			if !ok {
				return fmt.Errorf("account is a %T", account)
			}
			if string(oidc.GetTenantedDeploymentMode()) != mode || len(oidc.GetTenantIDs()) != tenantCount ||
				fmt.Sprint(oidc.GetTenantTags()) != fmt.Sprint(tags) || fmt.Sprint(oidc.CustomClaims) != fmt.Sprint(claims) {
				return fmt.Errorf("account on the server has mode %q, tenants %v, tags %v, claims %v",
					oidc.GetTenantedDeploymentMode(), oidc.GetTenantIDs(), oidc.GetTenantTags(), oidc.CustomClaims)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`
				tenanted_deployment_participation = "Tenanted"
				tenants                           = [octopusdeploy_tenant.alpha.id]
				tenant_tags                       = [octopusdeploy_tag.east.canonical_tag_name]
				custom_claims                     = { team = "platform" }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", "Tenanted"),
					resource.TestCheckResourceAttr(prefix, "tenants.#", "1"),
					resource.TestCheckResourceAttrPair(prefix, "tenants.0", "octopusdeploy_tenant.alpha", "id"),
					resource.TestCheckResourceAttr(prefix, "tenant_tags.#", "1"),
					resource.TestCheckResourceAttr(prefix, "tenant_tags.0", "Region/East"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.%", "1"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.team", "platform"),
					checkOnServer("Tenanted", 1, []string{"Region/East"}, map[string]string{"team": "platform"}),
				),
			},
			{
				Config: config(`
				tenanted_deployment_participation = "TenantedOrUntenanted"
				tenants                           = [octopusdeploy_tenant.beta.id]
				tenant_tags                       = [octopusdeploy_tag.west.canonical_tag_name]
				custom_claims                     = { team = "delivery", region = "west" }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", "TenantedOrUntenanted"),
					resource.TestCheckResourceAttr(prefix, "tenants.#", "1"),
					resource.TestCheckResourceAttrPair(prefix, "tenants.0", "octopusdeploy_tenant.beta", "id"),
					resource.TestCheckResourceAttr(prefix, "tenant_tags.0", "Region/West"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.%", "2"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.region", "west"),
					checkOnServer("TenantedOrUntenanted", 1, []string{"Region/West"}, map[string]string{"region": "west", "team": "delivery"}),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(`
				tenanted_deployment_participation = "Untenanted"
				tenants                           = []
				tenant_tags                       = []`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", "Untenanted"),
					resource.TestCheckResourceAttr(prefix, "tenants.#", "0"),
					resource.TestCheckResourceAttr(prefix, "tenant_tags.#", "0"),
					resource.TestCheckNoResourceAttr(prefix, "custom_claims.%"),
					checkOnServer("Untenanted", 0, []string{}, map[string]string{}),
				),
			},
		},
	})
}

// testAccTenantScopingDependencies returns a provider block for the space plus two tenants (beta is
// created after alpha) and two tenant tags (Region/East and Region/West).
func testAccTenantScopingDependencies(space *TestSpace) string {
	return space.ProviderConfig() + `
		resource "octopusdeploy_tag_set" "region" {
			name   = "Region"
			scopes = ["Tenant"]
		}

		resource "octopusdeploy_tag" "east" {
			name       = "East"
			color      = "#6e6e6e"
			tag_set_id = octopusdeploy_tag_set.region.id
		}

		resource "octopusdeploy_tag" "west" {
			name       = "West"
			color      = "#6e6e6e"
			tag_set_id = octopusdeploy_tag_set.region.id
		}

		resource "octopusdeploy_tenant" "alpha" {
			name = "Alpha"
		}

		resource "octopusdeploy_tenant" "beta" {
			name       = "Beta"
			depends_on = [octopusdeploy_tenant.alpha]
		}
	`
}

// TODO: Add back once supported in octopusdeploy/octopusdeploy docker hub

//import (
//	"fmt"
//	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
//	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
//	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
//	"strings"
//	"testing"
//)
//
//func TestAccGenericOidcAccountBasic(t *testing.T) {
//	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
//	resourceName := "octopusdeploy_generic_oidc_account." + localName
//
//	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
//	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
//	tenantedDeploymentParticipation := core.TenantedDeploymentModeTenantedOrUntenanted
//
//	executionKeys := []string{"space"}
//	audience := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
//	updatedAudience := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
//
//	config := testGenericOidcAccountBasic(localName, name, description, tenantedDeploymentParticipation, executionKeys, audience)
//	updateConfig := testGenericOidcAccountBasic(localName, name, description, tenantedDeploymentParticipation, executionKeys, updatedAudience)
//
//	resource.Test(t, resource.TestCase{
//		PreCheck:                 func() { TestAccPreCheck(t) },
//		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
//		Steps: []resource.TestStep{
//			{
//				Config: config,
//				Check: resource.ComposeTestCheckFunc(
//					testAccountExists(resourceName),
//					resource.TestCheckResourceAttr(resourceName, "description", description),
//					resource.TestCheckResourceAttrSet(resourceName, "id"),
//					resource.TestCheckResourceAttr(resourceName, "name", name),
//					resource.TestCheckResourceAttrSet(resourceName, "space_id"),
//					resource.TestCheckResourceAttr(resourceName, "tenanted_deployment_participation", string(tenantedDeploymentParticipation)),
//					resource.TestCheckResourceAttr(resourceName, "execution_subject_keys.0", executionKeys[0]),
//					resource.TestCheckResourceAttr(resourceName, "audience", audience),
//				),
//				ResourceName: resourceName,
//			},
//			{
//				Config: updateConfig,
//				Check: resource.ComposeTestCheckFunc(
//					testAccountExists(resourceName),
//					resource.TestCheckResourceAttr(resourceName, "description", description),
//					resource.TestCheckResourceAttrSet(resourceName, "id"),
//					resource.TestCheckResourceAttr(resourceName, "name", name),
//					resource.TestCheckResourceAttrSet(resourceName, "space_id"),
//					resource.TestCheckResourceAttr(resourceName, "tenanted_deployment_participation", string(tenantedDeploymentParticipation)),
//					resource.TestCheckResourceAttr(resourceName, "execution_subject_keys.0", executionKeys[0]),
//					resource.TestCheckResourceAttr(resourceName, "audience", updatedAudience),
//				),
//				ResourceName: resourceName,
//			},
//		},
//	})
//}
//
//func testGenericOidcAccountBasic(localName string, name string, description string, tenantedDeploymentParticipation core.TenantedDeploymentMode, execution_subject_keys []string, audience string) string {
//
//	execKeysStr := fmt.Sprintf(`["%s"]`, strings.Join(execution_subject_keys, `", "`))
//
//	return fmt.Sprintf(`resource "octopusdeploy_generic_oidc_account" "%s" {
//		description = "%s"
//		name = "%s"
//		tenanted_deployment_participation = "%s"
//		execution_subject_keys = %s
//		audience = "%s"
//	}
//
//	data "octopusdeploy_accounts" "test" {
//		ids = [octopusdeploy_generic_oidc_account.%s.id]
//	}`, localName, description, name, tenantedDeploymentParticipation, execKeysStr, audience, localName)
//}
