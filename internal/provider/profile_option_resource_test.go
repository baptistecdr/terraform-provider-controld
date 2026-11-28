// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProfileOptionResource(t *testing.T) {
	profileName := testAccRandomName("tfacc-profile-option")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccProfileOptionResourceConfig(profileName, true, "30"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("controld_profile_option.test", "name", "ttl_blck"),
					resource.TestCheckResourceAttr("controld_profile_option.test", "status", "true"),
					resource.TestCheckResourceAttr("controld_profile_option.test", "value", "30"),
					resource.TestCheckResourceAttrSet("controld_profile_option.test", "id"),
				),
			},
			// Update and Read testing
			{
				Config: testAccProfileOptionResourceConfig(profileName, false, "60"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("controld_profile_option.test", "status", "false"),
					resource.TestCheckResourceAttr("controld_profile_option.test", "value", "60"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccProfileOptionResourceConfig(profileName string, status bool, value string) string {
	return fmt.Sprintf(`
resource "controld_profile" "test" {
  name = %[1]q
}

resource "controld_profile_option" "test" {
  profile_id = controld_profile.test.id
  name       = "ttl_blck"
  status     = %[2]t
  value      = %[3]q
}
`, profileName, status, value)
}
