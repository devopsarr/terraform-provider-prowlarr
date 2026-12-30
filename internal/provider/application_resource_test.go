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

func TestAccApplicationResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Unauthorized Create
			{
				Config:      testAccApplicationResourceConfig("error", "http://localhost:9696") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Create and Read testing
			{
				Config: testAccApplicationResourceConfig("resourceTest", "http://localhost:9696"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("prowlarr_application.test", "prowlarr_url", "http://localhost:9696"),
					resource.TestCheckResourceAttrSet("prowlarr_application.test", "id"),
				),
			},
			// Unauthorized Read
			{
				Config:      testAccApplicationResourceConfig("error", "http://localhost:9696") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Update and Read testing
			{
				Config: testAccApplicationResourceConfig("resourceTest", "https://localhost:6969"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("prowlarr_application.test", "prowlarr_url", "https://localhost:6969"),
				),
			},
			// ImportState testing
			{
				ResourceName:            "prowlarr_application.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key"},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccApplicationResourceConfig(name, prowlarr string) string {
	return fmt.Sprintf(`
	resource "prowlarr_application" "test" {
		name = "%s"
		sync_level = "disabled"
		implementation  = "Lidarr"
		config_contract = "LidarrSettings"

		base_url = "http://localhost:8686"
		prowlarr_url = "%s"
		api_key = "APIKey"
		sync_categories = [3000, 3010, 3030]
	}`, name, prowlarr)
}

func TestApplicationSyncBoolFieldsRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	sonarr := ApplicationSonarr{
		ID:                  types.Int64Value(1),
		Name:                types.StringValue("Sonarr"),
		SyncLevel:           types.StringValue("fullSync"),
		BaseURL:             types.StringValue("http://localhost:8989"),
		ProwlarrURL:         types.StringValue("http://localhost:9696"),
		APIKey:              types.StringValue("secret"),
		Tags:                types.SetValueMust(types.Int64Type, nil),
		SyncCategories:      types.SetValueMust(types.Int64Type, nil),
		AnimeSyncCategories: types.SetValueMust(types.Int64Type, nil),
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: types.BoolValue(true),
		SyncAnimeStandardFormatSearch:                   types.BoolValue(false),
	}

	var diags diag.Diagnostics

	req := sonarr.read(ctx, &diags)
	require.False(t, diags.HasError())

	fieldMap := make(map[string]any, len(req.GetFields()))
	for _, f := range req.GetFields() {
		fieldMap[f.GetName()] = f.GetValue()
	}

	assert.Equal(t, true, fieldMap["syncRejectBlocklistedTorrentHashesWhileGrabbing"])
	assert.Equal(t, false, fieldMap["syncAnimeStandardFormatSearch"])

	var outSonarr ApplicationSonarr
	outSonarr.write(ctx, req, &diags)
	require.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(true), outSonarr.SyncRejectBlocklistedTorrentHashesWhileGrabbing)
	assert.Equal(t, types.BoolValue(false), outSonarr.SyncAnimeStandardFormatSearch)

	// Verify ApplicationsDataSource SetValueFrom works with Application.getType().
	genericApps := []Application{*outSonarr.toApplication()}
	appList, listDiags := types.SetValueFrom(ctx, Application{}.getType(), genericApps)
	require.False(t, listDiags.HasError())
	assert.Len(t, appList.Elements(), 1)

	// Verify Radarr/Whisparr/Lidarr/Readarr round-trip syncRejectBlocklistedTorrentHashesWhileGrabbing
	// without emitting syncAnimeStandardFormatSearch.
	radarr := ApplicationRadarr{
		ID:             types.Int64Value(2),
		Name:           types.StringValue("Radarr"),
		SyncLevel:      types.StringValue("fullSync"),
		BaseURL:        types.StringValue("http://localhost:7878"),
		ProwlarrURL:    types.StringValue("http://localhost:9696"),
		APIKey:         types.StringValue("secret"),
		Tags:           types.SetValueMust(types.Int64Type, nil),
		SyncCategories: types.SetValueMust(types.Int64Type, nil),
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: types.BoolValue(true),
	}

	radarrReq := radarr.read(ctx, &diags)
	require.False(t, diags.HasError())

	radarrFields := make(map[string]any, len(radarrReq.GetFields()))
	for _, f := range radarrReq.GetFields() {
		radarrFields[f.GetName()] = f.GetValue()
	}

	assert.Equal(t, true, radarrFields["syncRejectBlocklistedTorrentHashesWhileGrabbing"])
	_, hasAnime := radarrFields["syncAnimeStandardFormatSearch"]
	assert.False(t, hasAnime)

	var outRadarr ApplicationRadarr
	outRadarr.write(ctx, radarrReq, &diags)
	require.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(true), outRadarr.SyncRejectBlocklistedTorrentHashesWhileGrabbing)

	// Verify Whisparr, Lidarr, Readarr conversion round-trips.
	whisparr := ApplicationWhisparr{
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: types.BoolValue(true),
		Tags:           types.SetValueMust(types.Int64Type, nil),
		SyncCategories: types.SetValueMust(types.Int64Type, nil),
	}
	wReq := whisparr.read(ctx, &diags)
	require.False(t, diags.HasError())

	var outWhisparr ApplicationWhisparr
	outWhisparr.write(ctx, wReq, &diags)
	assert.Equal(t, types.BoolValue(true), outWhisparr.SyncRejectBlocklistedTorrentHashesWhileGrabbing)

	lidarr := ApplicationLidarr{
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: types.BoolValue(true),
		Tags:           types.SetValueMust(types.Int64Type, nil),
		SyncCategories: types.SetValueMust(types.Int64Type, nil),
	}
	lReq := lidarr.read(ctx, &diags)
	require.False(t, diags.HasError())

	var outLidarr ApplicationLidarr
	outLidarr.write(ctx, lReq, &diags)
	assert.Equal(t, types.BoolValue(true), outLidarr.SyncRejectBlocklistedTorrentHashesWhileGrabbing)

	readarr := ApplicationReadarr{
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: types.BoolValue(true),
		Tags:           types.SetValueMust(types.Int64Type, nil),
		SyncCategories: types.SetValueMust(types.Int64Type, nil),
	}
	rReq := readarr.read(ctx, &diags)
	require.False(t, diags.HasError())

	var outReadarr ApplicationReadarr
	outReadarr.write(ctx, rReq, &diags)
	assert.Equal(t, types.BoolValue(true), outReadarr.SyncRejectBlocklistedTorrentHashesWhileGrabbing)

	// Verify unknown/null bools are omitted from API request fields.
	emptySonarr := ApplicationSonarr{
		Tags:                types.SetValueMust(types.Int64Type, nil),
		SyncCategories:      types.SetValueMust(types.Int64Type, nil),
		AnimeSyncCategories: types.SetValueMust(types.Int64Type, nil),
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: types.BoolUnknown(),
		SyncAnimeStandardFormatSearch:                   types.BoolNull(),
	}
	emptyReq := emptySonarr.read(ctx, &diags)
	require.False(t, diags.HasError())

	for _, f := range emptyReq.GetFields() {
		assert.NotEqual(t, "syncRejectBlocklistedTorrentHashesWhileGrabbing", f.GetName())
		assert.NotEqual(t, "syncAnimeStandardFormatSearch", f.GetName())
	}

	// Verify WriteFields handles API response with both bools set.
	apiApp := prowlarr.NewApplicationResource()
	f1 := *prowlarr.NewField()
	f1.SetName("syncRejectBlocklistedTorrentHashesWhileGrabbing")
	f1.SetValue(true)
	f2 := *prowlarr.NewField()
	f2.SetName("syncAnimeStandardFormatSearch")
	f2.SetValue(true)
	apiApp.SetFields([]prowlarr.Field{f1, f2})

	var written Application
	written.write(ctx, apiApp, &diags)
	require.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(true), written.SyncRejectBlocklistedTorrentHashesWhileGrabbing)
	assert.Equal(t, types.BoolValue(true), written.SyncAnimeStandardFormatSearch)
}
