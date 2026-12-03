// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	controld "github.com/baptistecdr/controld-go"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
			// Import reads the enabled status and value back from ListProfiles.
			{
				ResourceName:      "controld_profile_option.test",
				ImportState:       true,
				ImportStateVerify: true,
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

func TestOptionIsToggle(t *testing.T) {
	options := []controld.ProfilesOption{
		{PK: "safesearch", Type: controld.Toggle},
		{PK: "ttl_blck", Type: controld.Field},
	}
	for _, tc := range []struct {
		name       string
		wantToggle bool
		wantError  bool
	}{
		{"safesearch", true, false},
		{"ttl_blck", false, false},
		{"unknown", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isToggle, err := optionIsToggle(tc.name, options)
			if isToggle != tc.wantToggle || (err != nil) != tc.wantError {
				t.Errorf("optionIsToggle(%q) = %t, %v", tc.name, isToggle, err)
			}
		})
	}
}

func TestReadProfileOption(t *testing.T) {
	for _, tc := range []struct {
		name       string
		profiles   []controld.Profile
		wantFound  bool
		wantStatus bool
		wantValue  types.String
		wantError  bool
	}{
		{
			name: "numeric value",
			profiles: []controld.Profile{{PK: "p", Details: &controld.ProfileDetails{
				Options: controld.ProfileOptions{Data: []controld.ProfileOptionValue{{PK: "ai_malware", Value: 0.7}}},
			}}},
			wantFound: true, wantStatus: true, wantValue: types.StringValue("0.7"),
		},
		{
			name: "zero is still enabled",
			profiles: []controld.Profile{{PK: "p", Details: &controld.ProfileDetails{
				Options: controld.ProfileOptions{Data: []controld.ProfileOptionValue{{PK: "ai_malware", Value: float64(0)}}},
			}}},
			wantFound: true, wantStatus: true, wantValue: types.StringValue("0"),
		},
		{
			name: "text value",
			profiles: []controld.Profile{{PK: "p", Details: &controld.ProfileDetails{
				Options: controld.ProfileOptions{Data: []controld.ProfileOptionValue{{PK: "ai_malware", Value: "custom"}}},
			}}},
			wantFound: true, wantStatus: true, wantValue: types.StringValue("custom"),
		},
		{
			name: "toggle without value",
			profiles: []controld.Profile{{PK: "p", Details: &controld.ProfileDetails{
				Options: controld.ProfileOptions{Data: []controld.ProfileOptionValue{{PK: "ai_malware"}}},
			}}},
			wantFound: true, wantStatus: true, wantValue: types.StringNull(),
		},
		{
			name:      "disabled option retains unobservable value",
			profiles:  []controld.Profile{{PK: "p", Details: &controld.ProfileDetails{}}},
			wantFound: true, wantValue: types.StringValue("old"),
		},
		{
			name:      "missing profile",
			profiles:  []controld.Profile{{PK: "other", Details: &controld.ProfileDetails{}}},
			wantValue: types.StringValue("old"),
		},
		{
			name:      "missing details must not imply disabled",
			profiles:  []controld.Profile{{PK: "p"}},
			wantFound: true, wantValue: types.StringValue("old"), wantError: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := ProfileOptionResourceModel{
				ProfileID: types.StringValue("p"), Name: types.StringValue("ai_malware"),
				Status: types.BoolValue(true), Value: types.StringValue("old"),
			}
			found, err := readProfileOption(&data, tc.profiles)
			if found != tc.wantFound || (err != nil) != tc.wantError {
				t.Fatalf("found = %t, err = %v", found, err)
			}
			if tc.wantFound && !tc.wantError && (data.Status.ValueBool() != tc.wantStatus || !data.Value.Equal(tc.wantValue)) {
				t.Errorf("status = %v, value = %v; want status %t, value %v", data.Status, data.Value, tc.wantStatus, tc.wantValue)
			}
		})
	}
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
