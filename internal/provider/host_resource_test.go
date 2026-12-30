package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/devopsarr/prowlarr-go/prowlarr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccHostResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Unauthorized Create
			{
				Config:      testAccHostResourceConfig("Prowlarr", "test") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Create and Read testing
			{
				Config: testAccHostResourceConfig("Prowlarr", "test"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("prowlarr_host.test", "port", "9696"),
					resource.TestCheckResourceAttr("prowlarr_host.test", "history_cleanup_days", "365"),
					resource.TestCheckResourceAttrSet("prowlarr_host.test", "id"),
				),
			},
			// Unauthorized Read
			{
				Config:      testAccHostResourceConfig("Prowlarr", "test") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Update and Read testing
			{
				Config: testAccHostResourceConfig("ProwlarrTest", "test"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("prowlarr_host.test", "port", "9696"),
				),
			},
			// Update and Read testing
			{
				Config: testAccHostResourceConfig("ProwlarrTest", "test1234"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("prowlarr_host.test", "port", "9696"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "prowlarr_host.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     "test1234",
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccHostResourceConfig(name, pass string) string {
	return fmt.Sprintf(`
	resource "prowlarr_host" "test" {
		launch_browser = true
		port = 9696
		history_cleanup_days = 365
		url_base = ""
		bind_address = "*"
		application_url =  ""
		instance_name = "%s"
		proxy = {
			enabled = false
		}
		ssl = {
			enabled = false
			certificate_validation = "enabled"
		}
		logging = {
			log_level      = "info"
			log_size_limit = 1
		}
		backup = {
			folder = "/backup"
			interval = 5
			retention = 10
		}
		authentication = {
			method = "forms"
			username = "test"
			password = "%s"
			required = "disabledForLocalAddresses"
		}
		update = {
			mechanism = "docker"
			branch = "develop"
		}
	}`, name, pass)
}

func TestHostHistoryCleanupDaysRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	const expectedDays int64 = 365

	apiHost := prowlarr.NewHostConfigResource()
	apiHost.SetId(1)
	apiHost.SetPort(9696)
	apiHost.SetHistoryCleanupDays(int32(expectedDays))
	apiHost.SetInstanceName("Prowlarr")
	apiHost.SetBindAddress("*")
	apiHost.SetUrlBase("")
	apiHost.SetApplicationUrl("")
	apiHost.SetLaunchBrowser(true)

	var state Host

	authObj, d := types.ObjectValueFrom(ctx, AuthConfig{}.getType().(types.ObjectType).AttributeTypes(), AuthConfig{
		Password: types.StringValue(""),
	})
	require.False(t, d.HasError())

	state.AuthConfig = authObj

	var diags diag.Diagnostics
	state.write(ctx, apiHost, &diags)
	require.False(t, diags.HasError())
	assert.Equal(t, types.Int64Value(expectedDays), state.HistoryCleanupDays)

	req := state.read(ctx, &diags)
	require.False(t, diags.HasError())
	assert.True(t, req.HasHistoryCleanupDays())
	assert.Equal(t, int32(expectedDays), req.GetHistoryCleanupDays())

	// When omitted (null or unknown), HistoryCleanupDays must not be sent.
	state.HistoryCleanupDays = types.Int64Unknown()
	reqUnknown := state.read(ctx, &diags)
	require.False(t, diags.HasError())
	assert.False(t, reqUnknown.HasHistoryCleanupDays())

	state.HistoryCleanupDays = types.Int64Null()
	reqNull := state.read(ctx, &diags)
	require.False(t, diags.HasError())
	assert.False(t, reqNull.HasHistoryCleanupDays())
}
