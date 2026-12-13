package provider

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const expectedKeyBytes = 4096 // NVS file encryption key size
var uuidRegex = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func TestAccNvsEncryptionKeyResourceBasic(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsEncryptionKeyResourceBasic,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("key"),
						knownvalue.StringFunc(func(v string) error {
							key, err := base64.StdEncoding.DecodeString(v)
							if err != nil {
								return err
							}
							if len(key) != expectedKeyBytes {
								return fmt.Errorf("key length (%d) don't match expected %d bytes", len(key), expectedKeyBytes)
							}
							return nil
						}),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("hmac"),
						knownvalue.StringExact(""),
					),
				},
			},
		},
	})
}

func TestAccNvsEncryptionKeyResourceEncrypted(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsEncryptionKeyResourceEncrypted,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("key"),
						knownvalue.StringFunc(func(v string) error {
							_, err := base64.StdEncoding.DecodeString(v)
							return err
						}),
					),
				},
			},
		},
	})
}

func TestAccNvsEncryptionKeyResourceEncryptedWo(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsEncryptionKeyResourceEncryptedWo,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("key"),
						knownvalue.StringFunc(func(v string) error {
							_, err := base64.StdEncoding.DecodeString(v)
							return err
						}),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("hmac"),
						knownvalue.Null(),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("hmac_wo"),
						knownvalue.Null(),
					),
				},
			},
		},
	})
}

func TestAccNvsEncryptionKeyResourceEncryptedGenHmac(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testNvsEncryptionKeyResourceEncryptedGenHmac,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("key"),
						knownvalue.StringFunc(func(v string) error {
							_, err := base64.StdEncoding.DecodeString(v)
							return err
						}),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("hmac"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("hmac_wo"),
						knownvalue.Null(),
					),
				},
			},
		},
	})
}

func TestAccNvsEncryptionKeyResourceEncryptedWoUpdate(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: getWithWoVersionNvsEncryptionKeyResource("1"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("key"),
						knownvalue.StringFunc(func(v string) error {
							_, err := base64.StdEncoding.DecodeString(v)
							return err
						}),
					),
				},
			},
			// Update to version 2 of attribute
			{
				Config: getWithWoVersionNvsEncryptionKeyResource("2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"esppartgen_nvs_encryption_key.test",
							plancheck.ResourceActionDestroyBeforeCreate,
						),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidRegex),
					),
					statecheck.ExpectKnownValue(
						"esppartgen_nvs_encryption_key.test",
						tfjsonpath.New("key"),
						knownvalue.StringFunc(func(v string) error {
							_, err := base64.StdEncoding.DecodeString(v)
							return err
						}),
					),
				},
			},
		},
	})
}

func TestAccNvsEncryptionKeyResourceErrors(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config:      testErrorNvsEncryptionKeyNoHmac,
				ExpectError: regexp.MustCompile("Missing HMAC key"),
			},
			{
				Config:      testErrorNvsEncryptionKeyNoWoVersion,
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				Config:      testErrorNvsEncryptionKeyBothHmac,
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				Config:      testErrorNvsEncryptionKeyNotBase64,
				ExpectError: regexp.MustCompile("Invalid Attribute Value"),
			},
		},
	})
}

const testNvsEncryptionKeyResourceBasic = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected     = false
}
`

const testNvsEncryptionKeyResourceEncrypted = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected     = true
  generate_hmac = false
  hmac          = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
}
`

const testNvsEncryptionKeyResourceEncryptedWo = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected       = true
  generate_hmac   = false
  hmac_wo         = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
  hmac_wo_version = 1
}
`

const testNvsEncryptionKeyResourceEncryptedGenHmac = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected     = true
  generate_hmac = true
}
`

func getWithWoVersionNvsEncryptionKeyResource(version string) string {
	return fmt.Sprintf(`
resource "esppartgen_nvs_encryption_key" "test" {
  protected       = true
  generate_hmac   = false
  hmac_wo         = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
  hmac_wo_version = %s
}
`, version)
}

const testErrorNvsEncryptionKeyNoHmac = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected     = true
  generate_hmac = false
}
`

const testErrorNvsEncryptionKeyNoWoVersion = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected       = true
  generate_hmac   = false
  hmac_wo         = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
}
`

const testErrorNvsEncryptionKeyBothHmac = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected       = true
  generate_hmac   = false
  hmac            = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
  hmac_wo         = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="
  hmac_wo_version = 1
}
`

const testErrorNvsEncryptionKeyNotBase64 = `
resource "esppartgen_nvs_encryption_key" "test" {
  protected       = true
  generate_hmac   = false
  hmac            = "NotB@se64!"
}
`
