package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tfmm/terraform-provider-immich/internal/client"
)

// assetAssociationResource manages the link between one parent object (a
// shared link or a tag) and one asset. Both parent and asset are immutable:
// changing either replaces the association.
type assetAssociationResource struct {
	client *client.Client

	typeSuffix string // e.g. "shared_link_asset"
	parentAttr string // e.g. "shared_link_id"
	desc       string
	parentDesc string

	add    func(ctx context.Context, c *client.Client, parentID, assetID string) error
	remove func(ctx context.Context, c *client.Client, parentID, assetID string) error
	// exists reports whether the association is present on the server.
	exists func(ctx context.Context, c *client.Client, parentID, assetID string) (bool, error)
}

var _ resource.Resource = &assetAssociationResource{}
var _ resource.ResourceWithImportState = &assetAssociationResource{}

func NewSharedLinkAssetResource() resource.Resource {
	return &assetAssociationResource{
		typeSuffix: "shared_link_asset",
		parentAttr: "shared_link_id",
		desc:       "Adds a single asset to an `INDIVIDUAL` Immich shared link. Use one resource per asset (for example with `for_each`). To replace the deprecated `asset_ids` attribute of `immich_shared_link`, see the migration guide in that resource's documentation.",
		parentDesc: "ID of the `INDIVIDUAL` shared link.",
		add: func(ctx context.Context, c *client.Client, p, a string) error {
			return c.AddSharedLinkAssets(ctx, p, []string{a})
		},
		remove: func(ctx context.Context, c *client.Client, p, a string) error {
			return c.RemoveSharedLinkAssets(ctx, p, []string{a})
		},
		exists: func(ctx context.Context, c *client.Client, p, a string) (bool, error) {
			link, err := c.GetSharedLink(ctx, p)
			if err != nil {
				return false, err
			}
			for _, asset := range link.Assets {
				if asset.ID == a {
					return true, nil
				}
			}
			return false, nil
		},
	}
}

func NewTagAssetResource() resource.Resource {
	return &assetAssociationResource{
		typeSuffix: "tag_asset",
		parentAttr: "tag_id",
		desc:       "Applies an Immich tag to a single asset. Use one resource per asset (for example with `for_each`). Earlier provider versions could not apply tags to assets, so there is nothing to migrate.",
		parentDesc: "ID of the tag to apply.",
		add: func(ctx context.Context, c *client.Client, p, a string) error {
			return c.AddTagAssets(ctx, p, []string{a})
		},
		remove: func(ctx context.Context, c *client.Client, p, a string) error {
			return c.RemoveTagAssets(ctx, p, []string{a})
		},
		exists: func(ctx context.Context, c *client.Client, p, a string) (bool, error) {
			asset, err := c.GetAsset(ctx, a)
			if err != nil {
				return false, err
			}
			for _, t := range asset.Tags {
				if t.ID == p {
					return true, nil
				}
			}
			return false, nil
		},
	}
}

func (r *assetAssociationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.typeSuffix
}

func (r *assetAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: r.desc,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier in the form `<" + r.parentAttr + ">/<asset_id>`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			r.parentAttr: schema.StringAttribute{
				Required:            true,
				MarkdownDescription: r.parentDesc,
				PlanModifiers:       replace,
			},
			"asset_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "ID of the asset.",
				PlanModifiers:       replace,
			},
		},
	}
}

func (r *assetAssociationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *assetAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var parent, asset types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(r.parentAttr), &parent)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("asset_id"), &asset)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.add(ctx, r.client, parent.ValueString(), asset.ValueString()); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create %s, got error: %s", r.typeSuffix, err))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(r.parentAttr), parent)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("asset_id"), asset)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parent.ValueString()+"/"+asset.ValueString())...)
}

func (r *assetAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var parent, asset types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(r.parentAttr), &parent)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("asset_id"), &asset)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ok, err := r.exists(ctx, r.client, parent.ValueString(), asset.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read %s, got error: %s", r.typeSuffix, err))
		return
	}
	if !ok {
		resp.State.RemoveResource(ctx)
	}
}

// Update is never called with changes because every attribute forces
// replacement, but the interface requires it.
func (r *assetAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.State.Raw = req.Plan.Raw
}

func (r *assetAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var parent, asset types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(r.parentAttr), &parent)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("asset_id"), &asset)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.remove(ctx, r.client, parent.ValueString(), asset.ValueString()); err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete %s, got error: %s", r.typeSuffix, err))
	}
}

func (r *assetAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parent, asset, ok := strings.Cut(req.ID, "/")
	if !ok || parent == "" || asset == "" || strings.Contains(asset, "/") {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("Expected `<%s>/<asset_id>`, got %q.", r.parentAttr, req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(r.parentAttr), parent)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("asset_id"), asset)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
