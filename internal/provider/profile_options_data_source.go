// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	controld "github.com/baptistecdr/controld-go"
)

var (
	_ datasource.DataSource              = &ProfileOptionsDataSource{}
	_ datasource.DataSourceWithConfigure = &ProfileOptionsDataSource{}
)

func NewProfileOptionsDataSource() datasource.DataSource {
	return &ProfileOptionsDataSource{}
}

// ProfileOptionsDataSource lists the options that can be configured on a
// ControlD profile.
type ProfileOptionsDataSource struct {
	client *controld.API
}

type ProfileOptionDataSourceModel struct {
	Name         types.String `tfsdk:"name"`
	Title        types.String `tfsdk:"title"`
	Description  types.String `tfsdk:"description"`
	Type         types.String `tfsdk:"type"`
	DefaultValue types.String `tfsdk:"default_value"`
	InfoURL      types.String `tfsdk:"info_url"`
}

type ProfileOptionsDataSourceModel struct {
	ID      types.String                   `tfsdk:"id"`
	Options []ProfileOptionDataSourceModel `tfsdk:"options"`
}

func (d *ProfileOptionsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_profile_options"
}

func (d *ProfileOptionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the options that can be configured on a ControlD profile (see the `controld_profile_option` resource).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Placeholder identifier.",
			},
			"options": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "The list of available profile options.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The option identifier (PK), usable as `name` in a `controld_profile_option` resource.",
						},
						"title": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The human-readable title of the option.",
						},
						"description": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "What the option does.",
						},
						"type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The option type: `toggle`, `field`, or `dropdown`.",
						},
						"default_value": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The option's default value, JSON-encoded. For `toggle` and `field` options this is a scalar (e.g. `0`, `10`); for `dropdown` options it is the JSON list or map of accepted choices (use `jsondecode()` to inspect it).",
						},
						"info_url": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "A link to the documentation for the option.",
						},
					},
				},
			},
		},
	}
}

func (d *ProfileOptionsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client, ok := configureClient(req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	d.client = client
}

func (d *ProfileOptionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ProfileOptionsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	options, err := d.client.ListProfilesOptions(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to List Profile Options", err.Error())
		return
	}

	data.ID = types.StringValue("profile_options")
	data.Options = make([]ProfileOptionDataSourceModel, 0, len(options))
	for _, o := range options {
		defaultValue, err := json.Marshal(o.DefaultValue)
		if err != nil {
			resp.Diagnostics.AddError("Unable to Encode Option Default Value", err.Error())
			return
		}
		data.Options = append(data.Options, ProfileOptionDataSourceModel{
			Name:         types.StringValue(o.PK),
			Title:        types.StringValue(o.Title),
			Description:  types.StringValue(o.Description),
			Type:         types.StringValue(string(o.Type)),
			DefaultValue: types.StringValue(string(defaultValue)),
			InfoURL:      types.StringValue(o.InfoURL),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
