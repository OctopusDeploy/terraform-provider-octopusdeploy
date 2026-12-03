package octopusdeploy_framework

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployDynamicWorkerPoolBasic(t *testing.T) {
	useOctopusAPIStub(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_dynamic_worker_pool." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	workerType := "WindowsDefault"
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	isDefault := false
	sortOrder := acctest.RandIntRange(50, 100)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "worker_type", workerType),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "is_default", strconv.FormatBool(isDefault)),
					resource.TestCheckResourceAttr(prefix, "sort_order", strconv.Itoa(sortOrder)),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "can_add_workers", "false"),
				),
				Config: testAccDynamicWorkerPoolBasic(localName, name, workerType, description, isDefault, sortOrder, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployDynamicWorkerPoolUpdate(t *testing.T) {
	useOctopusAPIStub(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_dynamic_worker_pool." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	workerType := "WindowsDefault"
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	isDefault := false
	sortOrder := acctest.RandIntRange(50, 100)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "sort_order", strconv.Itoa(sortOrder)),
				),
				Config: testAccDynamicWorkerPoolBasic(localName, name, workerType, description, isDefault, sortOrder, space.ID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
					resource.TestCheckResourceAttr(prefix, "sort_order", strconv.Itoa(sortOrder)), // The server ignores sort order on update
				),
				Config: testAccDynamicWorkerPoolBasic(localName, newName, workerType, newDescription, isDefault, sortOrder, space.ID),
			},
		},
	})
}

// The server replaces a sort order of 0 with its own on create. The apply must succeed and, as in 1.22.1, the next
// plan shows the difference.
func TestAccOctopusDeployDynamicWorkerPoolZeroSortOrder(t *testing.T) {
	useOctopusAPIStub(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_dynamic_worker_pool." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccDynamicWorkerPoolBasic(localName, name, "UbuntuDefault", "", false, 0, space.ID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "sort_order", "0"),
				),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccOctopusDeployDynamicWorkerPoolMinimal(t *testing.T) {
	useOctopusAPIStub(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_dynamic_worker_pool." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	workerType := "WindowsDefault"

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "worker_type", workerType),
					resource.TestCheckResourceAttrSet(prefix, "id"),
				),
				Config: testAccDynamicWorkerPoolMinimal(localName, name, workerType, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployDynamicWorkerPoolImport(t *testing.T) {
	useOctopusAPIStub(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_dynamic_worker_pool." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	workerType := "WindowsDefault"
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	isDefault := false
	sortOrder := acctest.RandIntRange(50, 100)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccDynamicWorkerPoolBasic(localName, name, workerType, description, isDefault, sortOrder, space.ID),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDynamicWorkerPoolImportStateIdFunc(resourceName),
			},
		},
	})
}

func testAccDynamicWorkerPoolBasic(localName, name, workerType, description string, isDefault bool, sortOrder int, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_dynamic_worker_pool" "%s" {
		name        = "%s"
		worker_type = "%s"
		description = "%s"
		is_default  = %v
		sort_order  = %v
		space_id    = "%s"
	}`, localName, name, workerType, description, isDefault, sortOrder, spaceID)
}

func testAccDynamicWorkerPoolMinimal(localName, name, workerType, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_dynamic_worker_pool" "%s" {
		name        = "%s"
		worker_type = "%s"
		space_id    = "%s"
	}`, localName, name, workerType, spaceID)
}

func testAccDynamicWorkerPoolImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}
