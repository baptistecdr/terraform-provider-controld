// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	controld "github.com/baptistecdr/controld-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestFindFilter(t *testing.T) {
	for _, tc := range []struct {
		name           string
		filter         string
		externalStatus int
		wantFound      bool
		wantStatus     bool
		wantErr        bool
	}{
		{name: "native", filter: "malware", externalStatus: http.StatusOK, wantFound: true, wantStatus: true},
		{name: "external enabled", filter: "x-hagezi-normal", externalStatus: http.StatusOK, wantFound: true, wantStatus: true},
		{name: "external disabled", filter: "x-1hosts-lite", externalStatus: http.StatusOK, wantFound: true},
		{name: "unknown", filter: "missing", externalStatus: http.StatusOK},
		// An API error must not be mistaken for a missing filter, which would
		// remove the resource from the state.
		{name: "external list error", filter: "x-hagezi-normal", externalStatus: http.StatusBadRequest, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /profiles/p1/filters", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprint(w, `{"success":true,"body":{"filters":[{"PK":"malware","status":1}]}}`)
			})
			mux.HandleFunc("GET /profiles/p1/filters/external", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.externalStatus)
				_, _ = fmt.Fprint(w, `{"success":true,"body":{"filters":[{"PK":"x-1hosts-lite","status":0},{"PK":"x-hagezi-normal","status":1}]}}`)
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			client, err := controld.New("test-token", controld.BaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}

			got, err := (&FilterResource{client: client}).findFilter(t.Context(), "p1", tc.filter)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error: %t", err, tc.wantErr)
			}
			if (got != nil) != tc.wantFound {
				t.Fatalf("filter = %v, want found: %t", got, tc.wantFound)
			}
			if got != nil && (got.PK != tc.filter || bool(got.Status) != tc.wantStatus) {
				t.Fatalf("filter = %s (status %t), want %s (status %t)", got.PK, bool(got.Status), tc.filter, tc.wantStatus)
			}
		})
	}
}

func TestAccFilterResource(t *testing.T) {
	testAccFilterResource(t, "malware")
}

// TestAccFilterResource_external covers third-party filters, which ControlD
// lists separately from the native ones.
func TestAccFilterResource_external(t *testing.T) {
	testAccFilterResource(t, "x-hagezi-normal")
}

func testAccFilterResource(t *testing.T, filter string) {
	t.Helper()
	profileName := testAccRandomName("tfacc-filter")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccFilterResourceConfig(profileName, filter, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("controld_filter.test", "filter", filter),
					resource.TestCheckResourceAttr("controld_filter.test", "status", "true"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "controld_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccFilterImportStateIDFunc("controld_filter.test"),
			},
			// Update and Read testing
			{
				Config: testAccFilterResourceConfig(profileName, filter, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("controld_filter.test", "status", "false"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// testAccFilterImportStateIDFunc builds the "profile_id/filter" composite
// identifier controld_filter expects on import.
func testAccFilterImportStateIDFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("resource not found: %s", resourceName)
		}
		return fmt.Sprintf("%s/%s", rs.Primary.Attributes["profile_id"], rs.Primary.Attributes["filter"]), nil
	}
}

// testAccFilterResourceConfig expects a filter identifier that exists in the
// live API.
func testAccFilterResourceConfig(profileName, filter string, status bool) string {
	return fmt.Sprintf(`
resource "controld_profile" "test" {
  name = %[1]q
}

resource "controld_filter" "test" {
  profile_id = controld_profile.test.id
  filter     = %[2]q
  status     = %[3]t
}
`, profileName, filter, status)
}
