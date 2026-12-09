package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tfmm/terraform-provider-immich/internal/client"
)

var _ datasource.DataSource = &pluginsDataSource{}

func NewPluginsDataSource() datasource.DataSource {
	return &pluginsDataSource{}
}

type pluginsDataSource struct {
	client *client.Client
}

type pluginsDataSourceModel struct {
	Plugins []pluginModel `tfsdk:"plugins"`
}

type pluginModel struct {
	ID          types.String        `tfsdk:"id"`
	Name        types.String        `tfsdk:"name"`
	Title       types.String        `tfsdk:"title"`
	Description types.String        `tfsdk:"description"`
	Author      types.String        `tfsdk:"author"`
	Version     types.String        `tfsdk:"version"`
	Methods     []pluginMethodModel `tfsdk:"methods"`
}

type pluginMethodModel struct {
	Key         types.String   `tfsdk:"key"`
	Name        types.String   `tfsdk:"name"`
	Title       types.String   `tfsdk:"title"`
	Description types.String   `tfsdk:"description"`
	Types       []types.String `tfsdk:"types"`
}

func (d *pluginsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_plugins"
}

func (d *pluginsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, MarkdownDescription: desc}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves the installed Immich workflow plugins and the methods they provide. Method keys are used as `method` in `immich_workflow` steps.",
		Attributes: map[string]schema.Attribute{
			"plugins": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of plugins.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":          str("Unique identifier for the plugin."),
						"name":        str("Plugin name."),
						"title":       str("Plugin title."),
						"description": str("Plugin description."),
						"author":      str("Plugin author."),
						"version":     str("Plugin version."),
						"methods": schema.ListNestedAttribute{
							Computed:            true,
							MarkdownDescription: "Methods provided by the plugin.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key":         str("Method key, as used in workflow steps."),
									"name":        str("Method name."),
									"title":       str("Method title."),
									"description": str("Method description."),
									"types": schema.ListAttribute{
										Computed:            true,
										ElementType:         types.StringType,
										MarkdownDescription: "Workflow types the method applies to.",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *pluginsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.client = c
}

func (d *pluginsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data pluginsDataSourceModel

	plugins, err := d.client.GetPlugins(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read plugins, got error: %s", err))
		return
	}

	for _, p := range plugins {
		m := pluginModel{
			ID:          types.StringValue(p.ID),
			Name:        types.StringValue(p.Name),
			Title:       types.StringValue(p.Title),
			Description: types.StringValue(p.Description),
			Author:      types.StringValue(p.Author),
			Version:     types.StringValue(p.Version),
		}
		for _, method := range p.Methods {
			mm := pluginMethodModel{
				Key:         types.StringValue(method.Key),
				Name:        types.StringValue(method.Name),
				Title:       types.StringValue(method.Title),
				Description: types.StringValue(method.Description),
			}
			for _, t := range method.Types {
				mm.Types = append(mm.Types, types.StringValue(t))
			}
			m.Methods = append(m.Methods, mm)
		}
		data.Plugins = append(data.Plugins, m)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
