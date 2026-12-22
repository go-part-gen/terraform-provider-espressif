package provider

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccNvsPartitionBasic(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsPartitionBasic,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
			},
			{
				Config: testNvsPartitionBasicUpdated,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("size"),
						knownvalue.Int32Exact(8192),
					),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"espressif_nvs_partition.test",
							plancheck.ResourceActionUpdate,
						),
					},
				},
			},
		},
	})
}

func TestAccNvsPartitionBasicWo(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsPartitionBasicWo,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
			},
		},
	})
}

func TestAccNvsPartitionEncryption(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsPartitionBasicEncryption,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
			},
		},
	})
}

func TestAccNvsPartitionEncryptionWo(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsPartitionBasicEncryptionWo,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
			},
		},
	})
}

func TestAccNvsPartitionEncryptionAddEntry(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: getNvsEncryptionPartitionMultipleEntryResource(1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
			},
			{
				Config: getNvsEncryptionPartitionMultipleEntryResource(2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"espressif_nvs_partition.test",
							plancheck.ResourceActionUpdate,
						),
					},
				},
			},
			{
				Config: getNvsEncryptionPartitionMultipleEntryResource(1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"espressif_nvs_partition.test",
							plancheck.ResourceActionUpdate,
						),
					},
				},
			},
		},
	})
}

func TestAccNvsPartitionEncryptionDoesSomething(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsPartitionBasicEncryptionLongStr,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"espressif_nvs_partition.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
				},
				Check: resource.TestCheckResourceAttrWith(
					"espressif_nvs_partition.test",
					"file",
					func(value string) error {
						decoded, err := base64.StdEncoding.DecodeString(value)
						if err != nil {
							return err
						}
						if strings.Contains(string(decoded), longStr) {
							return fmt.Errorf(
								"encrypted file contains raw input string. Encryption didn't occur",
							)
						}
						return nil
					},
				),
			},
		},
	})
}

const testNvsPartitionBasic = `
resource "espressif_nvs_partition" "test" {
  version    = 2
  size       = 4096
  namespaces = ["ns1"]
  entries = [
    {
      namespace = "ns1"
      key       = "key1"
      value     = "10"
      encoding  = "i8"
    },
  ]
}
`

const testNvsPartitionBasicUpdated = `
resource "espressif_nvs_partition" "test" {
  version    = 1
  size       = 8192
  namespaces = ["ns1"]
  entries = [
    {
      namespace = "ns1"
      key       = "key1"
      value     = "20"
      encoding  = "i8"
    },
    {
      namespace = "ns1"
      key       = "key2"
      value     = "42"
      encoding  = "i32"
    },
  ]
}
`

const testNvsPartitionBasicWo = `
resource "espressif_nvs_partition" "test" {
  version    = 2
  size       = 4096
  namespaces = ["ns1"]
  entries = [
    {
      namespace        = "ns1"
      key              = "key1"
      value_wo         = "10"
      value_wo_version = 1
      encoding         = "i8"
    },
  ]
}
`

const testNvsPartitionBasicEncryption = `
resource "espressif_nvs_partition" "test" {
  version    = 2
  size       = 4096
  namespaces = ["ns1"]
  entries = [
    {
      namespace        = "ns1"
      key              = "key1"
      value_wo         = "10"
      value_wo_version = 1
      encoding         = "i8"
    },
  ]
  encryption = {
    key = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
  }
}
`

const testNvsPartitionBasicEncryptionWo = `
resource "espressif_nvs_partition" "test" {
  version    = 2
  size       = 4096
  namespaces = ["ns1"]
  entries = [
    {
      namespace        = "ns1"
      key              = "key1"
      value_wo         = "10"
      value_wo_version = 1
      encoding         = "i8"
    },
  ]
  encryption = {
    key_wo         = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
	key_wo_version = 1
  }
}
`

func getNvsEncryptionPartitionMultipleEntryResource(count int) string {
	head := `
resource "espressif_nvs_partition" "test" {
  version    = 2
  size       = 4096
  namespaces = ["ns1"]
  entries = [
`
	foot := `
  ]
}
`
	var body string
	for i := range count {
		body += fmt.Sprintf(`
    {
      namespace = "ns1"
      key       = "key%d"
      value     = "%d"
      encoding  = "i32"
    },`, i, i)
	}
	return head + body + foot
}

const longStr = "This string shouldn't be found in the resulting partition if encrypted. If found, it's bad bad bad..."

const testNvsPartitionBasicEncryptionLongStr = `
resource "espressif_nvs_partition" "test" {
  version    = 2
  size       = 4096
  namespaces = ["ns1"]
  entries = [
    {
      namespace = "ns1"
      key       = "key1"
      value     = "` + longStr + `"
      encoding  = "string"
    },
  ]
  encryption = {
    key_wo         = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
	key_wo_version = 1
  }
}
`
