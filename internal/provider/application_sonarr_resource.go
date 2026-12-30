package provider

import (
	"context"
	"strconv"

	"github.com/devopsarr/prowlarr-go/prowlarr"
	"github.com/devopsarr/terraform-provider-prowlarr/internal/helpers"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	applicationSonarrResourceName   = "application_sonarr"
	applicationSonarrImplementation = "Sonarr"
	applicationSonarrConfigContract = "SonarrSettings"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &ApplicationSonarrResource{}
	_ resource.ResourceWithImportState = &ApplicationSonarrResource{}
)

func NewApplicationSonarrResource() resource.Resource {
	return &ApplicationSonarrResource{}
}

// ApplicationSonarrResource defines the application implementation.
type ApplicationSonarrResource struct {
	client *prowlarr.APIClient
	auth   context.Context
}

// ApplicationSonarr describes the application data model.
type ApplicationSonarr struct {
	SyncCategories                                  types.Set    `tfsdk:"sync_categories"`
	AnimeSyncCategories                             types.Set    `tfsdk:"anime_sync_categories"`
	Tags                                            types.Set    `tfsdk:"tags"`
	Name                                            types.String `tfsdk:"name"`
	SyncLevel                                       types.String `tfsdk:"sync_level"`
	ProwlarrURL                                     types.String `tfsdk:"prowlarr_url"`
	BaseURL                                         types.String `tfsdk:"base_url"`
	APIKey                                          types.String `tfsdk:"api_key"`
	ID                                              types.Int64  `tfsdk:"id"`
	SyncRejectBlocklistedTorrentHashesWhileGrabbing types.Bool   `tfsdk:"sync_reject_blocklisted_torrent_hashes_while_grabbing"`
	SyncAnimeStandardFormatSearch                   types.Bool   `tfsdk:"sync_anime_standard_format_search"`
}

func (a ApplicationSonarr) toApplication() *Application {
	return &Application{
		SyncCategories:      a.SyncCategories,
		AnimeSyncCategories: a.AnimeSyncCategories,
		Tags:                a.Tags,
		Name:                a.Name,
		SyncLevel:           a.SyncLevel,
		ProwlarrURL:         a.ProwlarrURL,
		BaseURL:             a.BaseURL,
		APIKey:              a.APIKey,
		ID:                  a.ID,
		SyncRejectBlocklistedTorrentHashesWhileGrabbing: a.SyncRejectBlocklistedTorrentHashesWhileGrabbing,
		SyncAnimeStandardFormatSearch:                   a.SyncAnimeStandardFormatSearch,
		ConfigContract:                                  types.StringValue(applicationSonarrConfigContract),
		Implementation:                                  types.StringValue(applicationSonarrImplementation),
	}
}

func (a *ApplicationSonarr) fromApplication(application *Application) {
	a.Tags = application.Tags
	a.Name = application.Name
	a.ID = application.ID
	a.SyncLevel = application.SyncLevel
	a.SyncCategories = application.SyncCategories
	a.AnimeSyncCategories = application.AnimeSyncCategories
	a.BaseURL = application.BaseURL
	a.ProwlarrURL = application.ProwlarrURL
	a.APIKey = application.APIKey
	a.SyncRejectBlocklistedTorrentHashesWhileGrabbing = application.SyncRejectBlocklistedTorrentHashesWhileGrabbing
	a.SyncAnimeStandardFormatSearch = application.SyncAnimeStandardFormatSearch
}

func (r *ApplicationSonarrResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + applicationSonarrResourceName
}

func (r *ApplicationSonarrResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:Applications -->\nApplication Sonarr resource.\nFor more information refer to [Application](https://wiki.servarr.com/prowlarr/settings#applications) and [Sonarr](https://wiki.servarr.com/prowlarr/supported#sonarr).",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Application name.",
				Required:            true,
			},
			"sync_level": schema.StringAttribute{
				MarkdownDescription: "Sync level.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("addOnly", "disabled", "fullSync"),
				},
			},
			"tags": schema.SetAttribute{
				MarkdownDescription: "List of associated tags.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.Int64Type,
			},
			"id": schema.Int64Attribute{
				MarkdownDescription: "Application ID.",
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			// Field values
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Base URL.",
				Required:            true,
			},
			"prowlarr_url": schema.StringAttribute{
				MarkdownDescription: "Prowlarr URL.",
				Required:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key.",
				Required:            true,
				Sensitive:           true,
			},
			"sync_categories": schema.SetAttribute{
				MarkdownDescription: "Sync categories.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.Int64Type,
			},
			"anime_sync_categories": schema.SetAttribute{
				MarkdownDescription: "Anime sync categories.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.Int64Type,
			},
			"sync_reject_blocklisted_torrent_hashes_while_grabbing": schema.BoolAttribute{
				MarkdownDescription: "Sync reject blocklisted torrent hashes while grabbing.",
				Optional:            true,
				Computed:            true,
			},
			"sync_anime_standard_format_search": schema.BoolAttribute{
				MarkdownDescription: "Sync anime standard format search.",
				Optional:            true,
				Computed:            true,
			},
		},
	}
}

func (r *ApplicationSonarrResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if auth, client := resourceConfigure(ctx, req, resp); client != nil {
		r.client = client
		r.auth = auth
	}
}

func (r *ApplicationSonarrResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var application *ApplicationSonarr

	resp.Diagnostics.Append(req.Plan.Get(ctx, &application)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create new ApplicationSonarr
	request := application.read(ctx, &resp.Diagnostics)

	response, _, err := r.client.ApplicationAPI.CreateApplications(r.auth).ApplicationResource(*request).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Create, applicationSonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "created "+applicationSonarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	// Generate resource state struct
	application.write(ctx, response, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &application)...)
}

func (r *ApplicationSonarrResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var application *ApplicationSonarr

	resp.Diagnostics.Append(req.State.Get(ctx, &application)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get ApplicationSonarr current value
	response, _, err := r.client.ApplicationAPI.GetApplicationsById(r.auth, int32(application.ID.ValueInt64())).Execute()
	if err != nil {
		if helpers.IsNotFound(err) {
			tflog.Warn(ctx, "removing "+applicationSonarrResourceName+" from state, not found")
			resp.State.RemoveResource(ctx)

			return
		}

		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, applicationSonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "read "+applicationSonarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	// Map response body to resource schema attribute
	application.write(ctx, response, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &application)...)
}

func (r *ApplicationSonarrResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Get plan values
	var application *ApplicationSonarr

	resp.Diagnostics.Append(req.Plan.Get(ctx, &application)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Update ApplicationSonarr
	request := application.read(ctx, &resp.Diagnostics)

	response, _, err := r.client.ApplicationAPI.UpdateApplications(r.auth, strconv.Itoa(int(request.GetId()))).ApplicationResource(*request).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Update, applicationSonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "updated "+applicationSonarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	// Generate resource state struct
	application.write(ctx, response, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &application)...)
}

func (r *ApplicationSonarrResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var ID int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &ID)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete ApplicationSonarr current value
	_, err := r.client.ApplicationAPI.DeleteApplications(r.auth, int32(ID)).Execute()
	if err != nil && !helpers.IsNotFound(err) {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Delete, applicationSonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "deleted "+applicationSonarrResourceName+": "+strconv.Itoa(int(ID)))
	resp.State.RemoveResource(ctx)
}

func (r *ApplicationSonarrResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	helpers.ImportStatePassthroughIntID(ctx, path.Root("id"), req, resp)
	tflog.Trace(ctx, "imported "+applicationSonarrResourceName+": "+req.ID)
}

func (a *ApplicationSonarr) write(ctx context.Context, application *prowlarr.ApplicationResource, diags *diag.Diagnostics) {
	genericApplication := a.toApplication()
	genericApplication.write(ctx, application, diags)
	a.fromApplication(genericApplication)
}

func (a *ApplicationSonarr) read(ctx context.Context, diags *diag.Diagnostics) *prowlarr.ApplicationResource {
	return a.toApplication().read(ctx, diags)
}
