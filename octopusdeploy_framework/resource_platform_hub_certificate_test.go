package octopusdeploy_framework

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubcertificates"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"software.sslmate.com/src/go-pkcs12"
)

func TestAccPlatformHubCertificateLifecycle(t *testing.T) {
	tolerateCertificateGitLookupFailures(t)

	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	address := "octopusdeploy_platform_hub_certificate." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	updatedName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	slug := strings.ToLower(acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))
	commonName := strings.ToLower(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)) + ".example.com"
	replacementCommonName := strings.ToLower(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)) + ".example.com"
	password := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	replacementPassword := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	pfx := generatePlatformHubTestPfx(t, commonName, password)
	replacementPfx := generatePlatformHubTestPfx(t, replacementCommonName, replacementPassword)

	var firstID, firstThumbprint string
	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubCertificateCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": name, "notes": "first notes", "certificate_data": pfx, "password": password,
				}),
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubCertificateExists(address),
					captureStateAttribute(address, "id", &firstID),
					captureStateAttribute(address, "thumbprint", &firstThumbprint),
					resource.TestCheckResourceAttr(address, "name", name),
					resource.TestCheckResourceAttr(address, "notes", "first notes"),
					resource.TestCheckResourceAttrSet(address, "slug"),
					resource.TestCheckResourceAttr(address, "certificate_data_format", "Pkcs12"),
					resource.TestCheckResourceAttr(address, "has_private_key", "true"),
					resource.TestCheckResourceAttr(address, "self_signed", "true"),
					resource.TestCheckResourceAttr(address, "is_expired", "false"),
					resource.TestCheckResourceAttr(address, "archived", ""),
					resource.TestCheckResourceAttr(address, "subject_common_name", commonName),
					resource.TestCheckResourceAttr(address, "subject_alternative_names.#", "1"),
					resource.TestCheckResourceAttrSet(address, "thumbprint"),
					resource.TestCheckResourceAttrSet(address, "not_after"),
					resource.TestCheckResourceAttrSet(address, "serial_number"),
					resource.TestCheckResourceAttr(address, "version", "3"),
				),
			},
			{
				// Name, slug and notes change in place.
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": updatedName, "slug": slug, "notes": "second notes", "certificate_data": pfx, "password": password,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(address, "id", &firstID),
					resource.TestCheckResourceAttr(address, "name", updatedName),
					resource.TestCheckResourceAttr(address, "slug", slug),
					resource.TestCheckResourceAttr(address, "notes", "second notes"),
				),
			},
			{
				// Removing notes clears them; removing the slug keeps the current one.
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": updatedName, "certificate_data": pfx, "password": password,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(address, "id", &firstID),
					resource.TestCheckResourceAttr(address, "notes", ""),
					resource.TestCheckResourceAttr(address, "slug", slug),
					testPlatformHubCertificateNotes(address, ""),
				),
			},
			{
				// The certificate data and password are replaced in place, along with a notes change.
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": updatedName, "notes": "replaced", "certificate_data": replacementPfx, "password": replacementPassword,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(address, tfjsonpath.New("thumbprint")),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubCertificateExists(address),
					resource.TestCheckResourceAttrPtr(address, "id", &firstID),
					resource.TestCheckResourceAttr(address, "slug", slug),
					resource.TestCheckResourceAttr(address, "notes", "replaced"),
					resource.TestCheckResourceAttr(address, "subject_common_name", replacementCommonName),
					resource.TestCheckResourceAttr(address, "subject_alternative_names.0", "DNS Name="+replacementCommonName),
					resource.TestCheckResourceAttr(address, "password", replacementPassword),
					resource.TestCheckResourceAttr(address, "archived", ""),
					resource.TestCheckResourceAttr(address, "replaced_by", ""),
					testStateAttributeChanged(address, "thumbprint", &firstThumbprint),
					testPlatformHubCertificateArchivedCopies(address, 1),
				),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"certificate_data", "password"},
			},
		},
	})
}

// testPlatformHubCertificateArchivedCopies checks how many archived copies of replaced certificate data the server
// keeps for the certificate.
func testPlatformHubCertificateArchivedCopies(address string, expected int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		copies, err := platformHubCertificateArchivedCopies(attributes["id"], attributes["name"])
		if err != nil {
			return err
		}
		if len(copies) != expected {
			return fmt.Errorf("expected %d archived copies of Platform Hub certificate %s, found %d", expected, attributes["id"], len(copies))
		}
		return nil
	}
}

// platformHubCertificateArchivedCopies returns the archived certificates that hold data replaced on the certificate.
func platformHubCertificateArchivedCopies(id string, name string) ([]*platformhubcertificates.PlatformHubCertificate, error) {
	query := platformhubcertificates.PlatformHubCertificatesQuery{Archived: true, PartialName: name, Take: 1000}
	archived, err := platformhubcertificates.List(octoClient, query)
	if err != nil {
		return nil, err
	}
	var copies []*platformhubcertificates.PlatformHubCertificate
	for _, certificate := range archived.Items {
		if certificate.ReplacedBy == id {
			copies = append(copies, certificate)
		}
	}
	return copies, nil
}

func TestAccPlatformHubCertificatePem(t *testing.T) {
	tolerateCertificateGitLookupFailures(t)

	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	address := "octopusdeploy_platform_hub_certificate." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	commonName := strings.ToLower(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)) + ".example.com"
	replacementCommonName := strings.ToLower(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)) + ".example.com"
	password := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	var firstID, firstThumbprint, secondThumbprint string
	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubCertificateCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": name, "certificate_data": generatePlatformHubTestPem(t, commonName),
				}),
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubCertificateExists(address),
					captureStateAttribute(address, "id", &firstID),
					captureStateAttribute(address, "thumbprint", &firstThumbprint),
					resource.TestCheckResourceAttr(address, "certificate_data_format", "Pem"),
					resource.TestCheckResourceAttr(address, "has_private_key", "true"),
					resource.TestCheckResourceAttr(address, "notes", ""),
					resource.TestCheckNoResourceAttr(address, "password"),
					resource.TestCheckResourceAttr(address, "subject_common_name", commonName),
				),
			},
			{
				// Changing only the certificate data replaces it in place.
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": name, "certificate_data": generatePlatformHubTestPem(t, replacementCommonName),
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubCertificateExists(address),
					resource.TestCheckResourceAttrPtr(address, "id", &firstID),
					resource.TestCheckResourceAttr(address, "certificate_data_format", "Pem"),
					resource.TestCheckResourceAttr(address, "subject_common_name", replacementCommonName),
					testStateAttributeChanged(address, "thumbprint", &firstThumbprint),
					captureStateAttribute(address, "thumbprint", &secondThumbprint),
					testPlatformHubCertificateArchivedCopies(address, 1),
				),
			},
			{
				// Adding a password with PFX data replaces it in place again.
				Config: testPlatformHubCertificateConfig(localName, map[string]string{
					"name": name, "certificate_data": generatePlatformHubTestPfx(t, commonName, password), "password": password,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubCertificateExists(address),
					resource.TestCheckResourceAttrPtr(address, "id", &firstID),
					resource.TestCheckResourceAttr(address, "certificate_data_format", "Pkcs12"),
					resource.TestCheckResourceAttr(address, "subject_common_name", commonName),
					resource.TestCheckResourceAttr(address, "password", password),
					testStateAttributeChanged(address, "thumbprint", &secondThumbprint),
					testPlatformHubCertificateArchivedCopies(address, 2),
				),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"certificate_data", "password"},
			},
		},
	})
}

func TestAccPlatformHubCertificateDeletedOutsideTerraform(t *testing.T) {
	tolerateCertificateGitLookupFailures(t)
	hide := hidePlatformHubObjects(t)

	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	address := "octopusdeploy_platform_hub_certificate." + localName
	config := testPlatformHubCertificateConfig(localName, map[string]string{
		"name":             acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		"certificate_data": generatePlatformHubTestPem(t, strings.ToLower(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))+".example.com"),
	})

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubCertificateCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: deletedOutsideTerraformSteps(t, config, address, func(s *terraform.State) error {
			attributes, err := stateAttributes(s, address)
			if err != nil {
				return err
			}
			path := "/api/platformhub/certificates/" + attributes["id"]
			if err := sendAPIJSON(http.MethodPost, path+"/archive", nil, nil); err != nil {
				return err
			}
			err = deleteAPIPath(path)
			if err != nil && isCertificateGitLookupFailure(err) {
				// The server keeps the archived certificate; answer 404 for it as the server does once it is deleted.
				t.Logf("hiding Platform Hub certificate %s, which this server cannot delete: %s", attributes["id"], err)
				platformHubCertificatesLeftArchived.Store(attributes["id"], true)
				hide(path)
				return nil
			}
			return err
		}),
	})
}

// hidePlatformHubObjects points OCTOPUS_URL at a proxy to the test server for the rest of the test. GET requests for
// the paths passed to the returned function get a 404 reply, as if the object were deleted.
func hidePlatformHubObjects(t *testing.T) func(path string) {
	t.Helper()

	target, err := url.Parse(os.Getenv("OCTOPUS_URL"))
	if err != nil {
		t.Fatalf("invalid OCTOPUS_URL: %s", err)
	}

	var hidden sync.Map
	proxy := httputil.NewSingleHostReverseProxy(target)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := hidden.Load(r.URL.Path); ok && r.Method == http.MethodGet {
			writeStubJSON(w, http.StatusNotFound, map[string]any{"ErrorMessage": "The resource you requested was not found.", "Errors": []string{}})
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	t.Setenv("OCTOPUS_URL", server.URL)

	return func(path string) { hidden.Store(path, true) }
}

// On the shared test server, Platform Hub version control points at a Git repository the server cannot reach, and
// deleting a certificate fails on a Git usage lookup after it has been archived. A fresh server skips the lookup.
// tolerateCertificateGitLookupFailures lets the provider's delete pass in that case and records the certificate, so
// CheckDestroy accepts it as an archived leftover. Any other delete error still fails the test.
var platformHubCertificatesLeftArchived sync.Map

func tolerateCertificateGitLookupFailures(t *testing.T) {
	original := deletePlatformHubCertificate
	deletePlatformHubCertificate = func(client newclient.Client, id string) error {
		err := original(client, id)
		if err != nil && isCertificateGitLookupFailure(err) {
			t.Logf("Platform Hub certificate %s was archived but not deleted: %s", id, err)
			platformHubCertificatesLeftArchived.Store(id, true)
			return nil
		}
		return err
	}
	t.Cleanup(func() { deletePlatformHubCertificate = original })
}

var certificateGitLookupFailure = regexp.MustCompile(`\bGit (Repository|provider)\b`)

func isCertificateGitLookupFailure(err error) bool {
	return certificateGitLookupFailure.MatchString(err.Error())
}

func testPlatformHubCertificateCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_platform_hub_certificate" {
			continue
		}

		// Destroying the certificate also removes the archived copies of its replaced data.
		copies, err := platformHubCertificateArchivedCopies(rs.Primary.ID, rs.Primary.Attributes["name"])
		if err != nil {
			return err
		}
		if len(copies) > 0 {
			return fmt.Errorf("Platform Hub certificate (%s) still has %d archived copies", rs.Primary.ID, len(copies))
		}

		certificate, err := platformhubcertificates.GetByID(octoClient, rs.Primary.ID)
		if err != nil {
			if isNotFound(err) {
				continue
			}
			return err
		}

		if _, leftArchived := platformHubCertificatesLeftArchived.Load(rs.Primary.ID); leftArchived && certificate.Archived != "" {
			continue
		}
		return fmt.Errorf("Platform Hub certificate (%s) still exists", rs.Primary.ID)
	}
	return nil
}

func testPlatformHubCertificateExists(address string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		certificate, err := platformhubcertificates.GetByID(octoClient, attributes["id"])
		if err != nil {
			return err
		}
		if certificate.Archived != "" {
			return fmt.Errorf("Platform Hub certificate %s is archived", certificate.GetID())
		}
		return nil
	}
}

func testPlatformHubCertificateNotes(address string, notes string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		certificate, err := platformhubcertificates.GetByID(octoClient, attributes["id"])
		if err != nil {
			return err
		}
		if certificate.Notes != notes {
			return fmt.Errorf("expected notes %q on the server, got %q", notes, certificate.Notes)
		}
		return nil
	}
}

// testPlatformHubCertificateConfig writes a certificate with the given arguments, leaving out those not given.
func testPlatformHubCertificateConfig(localName string, arguments map[string]string) string {
	var body strings.Builder
	for _, name := range []string{"name", "slug", "notes", "certificate_data", "password"} {
		if value, ok := arguments[name]; ok {
			fmt.Fprintf(&body, "  %s = %q\n", name, value)
		}
	}
	return fmt.Sprintf("resource \"octopusdeploy_platform_hub_certificate\" %q {\n%s}\n", localName, body.String())
}

func captureStateAttribute(address string, attribute string, into *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		*into = attributes[attribute]
		return nil
	}
}

func testStateAttributeChanged(address string, attribute string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		if attributes[attribute] == *previous {
			return fmt.Errorf("expected %s.%s to change from %q", address, attribute, *previous)
		}
		return nil
	}
}

func newPlatformHubTestCertificate(t *testing.T, commonName string) (*rsa.PrivateKey, *x509.Certificate) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		DNSNames:     []string{commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return key, certificate
}

// generatePlatformHubTestPfx returns a base64-encoded PFX holding a new self-signed certificate and its key.
func generatePlatformHubTestPfx(t *testing.T, commonName string, password string) string {
	key, certificate := newPlatformHubTestCertificate(t, commonName)
	pfx, err := pkcs12.Modern.Encode(key, certificate, nil, password)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(pfx)
}

// generatePlatformHubTestPem returns a base64-encoded PEM bundle of a new self-signed certificate and its key.
func generatePlatformHubTestPem(t *testing.T, commonName string) string {
	key, certificate := newPlatformHubTestCertificate(t, commonName)
	bundle := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Raw})
	bundle = append(bundle, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})...)
	return base64.StdEncoding.EncodeToString(bundle)
}
