package provider

import (
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tfmm/terraform-provider-immich/internal/client"
)

var _ resource.Resource = &userPreferencesResource{}
var _ resource.ResourceWithImportState = &userPreferencesResource{}

func NewUserPreferencesResource() resource.Resource {
	return &userPreferencesResource{}
}

type userPreferencesResource struct {
	client *client.Client
}

type prefKind int

const (
	prefBool prefKind = iota
	prefInt
	prefString
)

// userPreferenceField maps a Terraform attribute to a property of the Immich
// user preferences DTO.
type userPreferenceField struct {
	attr    string
	section string
	key     string
	kind    prefKind
	desc    string
	oneOf   []string
}

var userPreferenceFields = []userPreferenceField{
	{attr: "albums_default_asset_order", section: "albums", key: "defaultAssetOrder", kind: prefString, desc: "Default sort order for assets in albums.", oneOf: []string{"asc", "desc"}},
	{attr: "avatar_color", section: "avatar", key: "color", kind: prefString, desc: "Avatar color.", oneOf: []string{"primary", "pink", "red", "yellow", "blue", "green", "purple", "orange", "gray", "amber"}},
	{attr: "cast_gcast_enabled", section: "cast", key: "gCastEnabled", kind: prefBool, desc: "Whether Google Cast is enabled."},
	{attr: "download_archive_size", section: "download", key: "archiveSize", kind: prefInt, desc: "Maximum archive size in bytes for multi-asset downloads."},
	{attr: "download_include_embedded_videos", section: "download", key: "includeEmbeddedVideos", kind: prefBool, desc: "Whether to include embedded videos (e.g. motion photos) in downloads."},
	{attr: "email_notifications_enabled", section: "emailNotifications", key: "enabled", kind: prefBool, desc: "Whether email notifications are enabled."},
	{attr: "email_notifications_album_invite", section: "emailNotifications", key: "albumInvite", kind: prefBool, desc: "Whether to send an email when invited to an album."},
	{attr: "email_notifications_album_update", section: "emailNotifications", key: "albumUpdate", kind: prefBool, desc: "Whether to send an email when an album is updated."},
	{attr: "folders_enabled", section: "folders", key: "enabled", kind: prefBool, desc: "Whether the folders view is enabled."},
	{attr: "folders_sidebar_web", section: "folders", key: "sidebarWeb", kind: prefBool, desc: "Whether folders appears in the web sidebar."},
	{attr: "memories_enabled", section: "memories", key: "enabled", kind: prefBool, desc: "Whether memories are enabled."},
	{attr: "memories_duration", section: "memories", key: "duration", kind: prefInt, desc: "Memory display duration."},
	{attr: "memories_sidebar_web", section: "memories", key: "sidebarWeb", kind: prefBool, desc: "Whether memories appears in the web sidebar."},
	{attr: "people_enabled", section: "people", key: "enabled", kind: prefBool, desc: "Whether the people view is enabled."},
	{attr: "people_minimum_faces", section: "people", key: "minimumFaces", kind: prefInt, desc: "Minimum number of faces before a person is shown."},
	{attr: "people_sidebar_web", section: "people", key: "sidebarWeb", kind: prefBool, desc: "Whether people appears in the web sidebar."},
	{attr: "ratings_enabled", section: "ratings", key: "enabled", kind: prefBool, desc: "Whether star ratings are enabled."},
	{attr: "recently_added_sidebar_web", section: "recentlyAdded", key: "sidebarWeb", kind: prefBool, desc: "Whether recently added appears in the web sidebar."},
	{attr: "shared_links_enabled", section: "sharedLinks", key: "enabled", kind: prefBool, desc: "Whether shared links are enabled."},
	{attr: "shared_links_sidebar_web", section: "sharedLinks", key: "sidebarWeb", kind: prefBool, desc: "Whether shared links appears in the web sidebar."},
	{attr: "tags_enabled", section: "tags", key: "enabled", kind: prefBool, desc: "Whether tags are enabled."},
	{attr: "tags_sidebar_web", section: "tags", key: "sidebarWeb", kind: prefBool, desc: "Whether tags appears in the web sidebar."},
}

func (r *userPreferencesResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_preferences"
}

func (r *userPreferencesResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"user_id": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "ID of the user whose preferences are managed.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
	}

	for _, f := range userPreferenceFields {
		desc := f.desc + " If omitted, the server value is left unmanaged."
		switch f.kind {
		case prefBool:
			attrs[f.attr] = schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: desc,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			}
		case prefInt:
			attrs[f.attr] = schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: desc,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			}
		case prefString:
			a := schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: desc,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}
			if len(f.oneOf) > 0 {
				a.Validators = []validator.String{stringOneOf(f.oneOf...)}
			}
			attrs[f.attr] = a
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a user's preferences through the admin API. Only attributes set in the configuration are managed; others are left as the server has them. Destroying this resource only removes it from state and does not reset the preferences.",
		Attributes:          attrs,
	}
}

func (r *userPreferencesResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData))
		return
	}
	r.client = c
}

type attrGetter func(ctx context.Context, p path.Path, target any) diag.Diagnostics

// buildUserPreferencesUpdate returns the preferences that have a known,
// non-null value according to get (normally the configuration).
func buildUserPreferencesUpdate(ctx context.Context, get attrGetter) (client.UserPreferences, diag.Diagnostics) {
	var diags diag.Diagnostics
	update := client.UserPreferences{}
	for _, f := range userPreferenceFields {
		var val any
		switch f.kind {
		case prefBool:
			var v types.Bool
			diags.Append(get(ctx, path.Root(f.attr), &v)...)
			if v.IsNull() || v.IsUnknown() {
				continue
			}
			val = v.ValueBool()
		case prefInt:
			var v types.Int64
			diags.Append(get(ctx, path.Root(f.attr), &v)...)
			if v.IsNull() || v.IsUnknown() {
				continue
			}
			val = v.ValueInt64()
		case prefString:
			var v types.String
			diags.Append(get(ctx, path.Root(f.attr), &v)...)
			if v.IsNull() || v.IsUnknown() {
				continue
			}
			val = v.ValueString()
		}
		if update[f.section] == nil {
			update[f.section] = map[string]any{}
		}
		update[f.section][f.key] = val
	}
	return update, diags
}

// setUserPreferencesState writes the server's preferences into state.
func setUserPreferencesState(ctx context.Context, state *tfsdk.State, userID string, prefs client.UserPreferences) diag.Diagnostics {
	var diags diag.Diagnostics
	diags.Append(state.SetAttribute(ctx, path.Root("user_id"), userID)...)
	for _, f := range userPreferenceFields {
		raw := prefs[f.section][f.key]
		var v any
		switch f.kind {
		case prefBool:
			b, ok := raw.(bool)
			v = types.BoolNull()
			if ok {
				v = types.BoolValue(b)
			}
		case prefInt:
			n, ok := raw.(float64)
			v = types.Int64Null()
			if ok {
				v = types.Int64Value(int64(n))
			}
		case prefString:
			str, ok := raw.(string)
			v = types.StringNull()
			if ok {
				v = types.StringValue(str)
			}
		}
		diags.Append(state.SetAttribute(ctx, path.Root(f.attr), v)...)
	}
	return diags
}

func (r *userPreferencesResource) write(ctx context.Context, config, plan attrGetter, state *tfsdk.State, diags *diag.Diagnostics) {
	var userID types.String
	diags.Append(plan(ctx, path.Root("user_id"), &userID)...)
	update, d := buildUserPreferencesUpdate(ctx, config)
	diags.Append(d...)
	if diags.HasError() {
		return
	}

	// An empty PATCH is valid and simply returns the current preferences.
	prefs, err := r.client.UpdateUserPreferences(ctx, userID.ValueString(), update)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to update user preferences, got error: %s", err))
		return
	}
	diags.Append(setUserPreferencesState(ctx, state, userID.ValueString(), prefs)...)
}

func (r *userPreferencesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.write(ctx, req.Config.GetAttribute, req.Plan.GetAttribute, &resp.State, &resp.Diagnostics)
}

func (r *userPreferencesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.write(ctx, req.Config.GetAttribute, req.Plan.GetAttribute, &resp.State, &resp.Diagnostics)
}

func (r *userPreferencesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var userID types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("user_id"), &userID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	prefs, err := r.client.GetUserPreferences(ctx, userID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read user preferences, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(setUserPreferencesState(ctx, &resp.State, userID.ValueString(), prefs)...)
}

// Delete only removes the resource from state: Immich has no way to delete
// preferences, and resetting them would silently discard user choices.
func (r *userPreferencesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *userPreferencesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("user_id"), req, resp)
}

// stringOneOf validates that a string is one of the allowed values.
type stringOneOfValidator struct{ allowed []string }

func stringOneOf(values ...string) validator.String { return stringOneOfValidator{allowed: values} }

func (v stringOneOfValidator) Description(ctx context.Context) string {
	return fmt.Sprintf("value must be one of: %v", v.allowed)
}

func (v stringOneOfValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v stringOneOfValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !slices.Contains(v.allowed, req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Value", fmt.Sprintf("Expected one of %v, got %q.", v.allowed, req.ConfigValue.ValueString()))
	}
}
