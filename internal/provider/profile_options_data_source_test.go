// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProfileOptionsDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "controld_profile_options" "test" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.controld_profile_options.test", "id"),
					resource.TestCheckResourceAttrSet("data.controld_profile_options.test", "options.0.name"),
					resource.TestCheckResourceAttrSet("data.controld_profile_options.test", "options.0.type"),
				),
			},
		},
	})
}
