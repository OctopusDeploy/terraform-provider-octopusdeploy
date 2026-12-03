package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// platformHubFeedStep is one configuration of a Platform Hub feed lifecycle test.
type platformHubFeedStep struct {
	// config holds the arguments of the feed apart from its name.
	config string
	// expect holds attribute values expected in state; absent holds attributes expected to be unset.
	expect map[string]string
	absent []string
	// secrets says whether the server holds a value for each sensitive API property, such as Password.
	secrets map[string]bool
}

// testPlatformHubFeedLifecycle creates a feed with the first step, applies each later step as an in-place update
// (the second renames the feed), then imports it. secrets are the sensitive attributes the server never returns.
func testPlatformHubFeedLifecycle(t *testing.T, resourceType string, secrets []string, steps ...platformHubFeedStep) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	address := resourceType + "." + localName
	names := []string{acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)}

	var testSteps []resource.TestStep
	for i, step := range steps {
		name := names[min(i, 1)]
		checks := []resource.TestCheckFunc{
			testPlatformHubFeedExists(address),
			resource.TestCheckResourceAttrSet(address, "id"),
			resource.TestCheckResourceAttr(address, "name", name),
		}
		for _, attribute := range sortedMapKeys(step.expect) {
			checks = append(checks, resource.TestCheckResourceAttr(address, attribute, step.expect[attribute]))
		}
		for _, attribute := range step.absent {
			checks = append(checks, resource.TestCheckNoResourceAttr(address, attribute))
		}
		for _, property := range sortedMapKeys(step.secrets) {
			checks = append(checks, testPlatformHubFeedSecretHasValue(address, property, step.secrets[property]))
		}

		testStep := resource.TestStep{
			Config: testPlatformHubFeedConfig(resourceType, localName, name, step.config),
			Check:  resource.ComposeTestCheckFunc(checks...),
		}
		if i > 0 {
			testStep.ConfigPlanChecks = resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
			}
		}
		testSteps = append(testSteps, testStep)
	}
	testSteps = append(testSteps, resource.TestStep{
		ResourceName:            address,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: secrets,
	})

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubFeedCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps:                    testSteps,
	})
}

// testPlatformHubFeedDeletedOutsideTerraform checks that a feed deleted outside Terraform is created again.
func testPlatformHubFeedDeletedOutsideTerraform(t *testing.T, resourceType string, config string) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	address := resourceType + "." + localName
	testDeletedOutsideTerraform(t,
		testPlatformHubFeedConfig(resourceType, localName, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), config),
		address,
		deleteGlobal(address, "platformhub/feeds"))
}

func testPlatformHubFeedConfig(resourceType string, localName string, name string, arguments string) string {
	return fmt.Sprintf("resource %q %q {\n  name = %q\n%s\n}\n", resourceType, localName, name, arguments)
}

func testPlatformHubFeedExists(address string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		_, err = platformhubfeeds.GetByID(octoClient, attributes["id"])
		return err
	}
}

// testPlatformHubFeedSecretHasValue checks whether the server holds a value for a sensitive property of the feed.
func testPlatformHubFeedSecretHasValue(address string, property string, hasValue bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		var feed map[string]any
		if err := sendAPIJSON(http.MethodGet, "/api/platformhub/feeds/"+attributes["id"], nil, &feed); err != nil {
			return err
		}
		value, _ := feed[property].(map[string]any)
		if got := value["HasValue"] == true; got != hasValue {
			return fmt.Errorf("expected %s.HasValue to be %t on the server, got %v", property, hasValue, feed[property])
		}
		return nil
	}
}

func testPlatformHubFeedCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if !strings.HasPrefix(rs.Type, "octopusdeploy_platform_hub_") || !strings.HasSuffix(rs.Type, "_feed") {
			continue
		}
		if _, err := platformhubfeeds.GetByID(octoClient, rs.Primary.ID); err == nil {
			return fmt.Errorf("Platform Hub feed (%s) still exists", rs.Primary.ID)
		} else if !isNotFound(err) {
			return err
		}
	}
	return nil
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
