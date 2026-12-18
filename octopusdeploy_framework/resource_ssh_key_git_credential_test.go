package octopusdeploy_framework

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"testing"
)

func TestSshKeyGitCredentialBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_ssh_key_git_credential." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	privateKey := testSshKeyGitCredentialPrivateKey(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "username", "git"),
					resource.TestCheckResourceAttr(resourceName, "key_name", "first-key"),
					resource.TestCheckResourceAttrSet(resourceName, "space_id"),
					resource.TestCheckResourceAttr(resourceName, "repository_restrictions.enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "repository_restrictions.allowed_repositories.#", "0"),
				),
				Config: testSshKeyGitCredential(localName, name, "git", "first-key", privateKey),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "key_name", "second-key"),
				),
				Config: testSshKeyGitCredential(localName, name, "git", "second-key", privateKey),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "username", "git"),
					resource.TestCheckNoResourceAttr(resourceName, "key_name"),
				),
				Config: testSshKeyGitCredential(localName, name, "git", "", privateKey),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "username"),
					resource.TestCheckNoResourceAttr(resourceName, "key_name"),
				),
				Config: testSshKeyGitCredential(localName, name, "", "", privateKey),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key", "passphrase"},
			},
		},
	})
}

// testSshKeyGitCredential leaves out username and key_name when their values are empty.
func testSshKeyGitCredential(localName string, name string, username string, keyName string, privateKey string) string {
	optionalAttributes := ""
	if username != "" {
		optionalAttributes += fmt.Sprintf("username = \"%s\"\n", username)
	}
	if keyName != "" {
		optionalAttributes += fmt.Sprintf("key_name = \"%s\"\n", keyName)
	}

	return fmt.Sprintf(`resource "octopusdeploy_ssh_key_git_credential" "%s" {
		name        = "%s"
		%s
		private_key = <<EOT
%sEOT
	}`, localName, name, optionalAttributes, privateKey)
}

func testSshKeyGitCredentialPrivateKey(t *testing.T) string {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
}
