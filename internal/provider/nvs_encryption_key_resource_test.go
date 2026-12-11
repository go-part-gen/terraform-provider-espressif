package provider

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const keyB64 = "z6MPhHi+SSq10QZwiKGit3cjl7g4TcHE+lA+6oPCWii38iIBNpNOF0gF4kR9acuQfTWDDOfGmZ5HgLoPr6JqDx/HC18="

var uuidRegex = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func TestAccNvsEncryptionKeyResource(t *testing.T) {
	//resource.UnitTest()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			// Create and Read testing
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
							if len(key) != 4096 {
								return fmt.Errorf("key length (%d) don't match expected 4096 bytes", len(key))
							}
							return nil
						}),
					),
				},
			},
			// Update and Read testing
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
			// Delete testing automatically occurs in TestCase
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

const testNvsEncryptionKeyResourceBasicEncryptedGen = `
resource "esppartgen_nvs_encryption_key" "my_key" {
  protected     = true
  generate_hmac = true
}
`
