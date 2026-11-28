// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	controld "github.com/baptistecdr/controld-go"
)

var (
	_ resource.Resource                = &ProfileOptionResource{}
	_ resource.ResourceWithConfigure   = &ProfileOptionResource{}
	_ resource.ResourceWithImportState = &ProfileOptionResource{}
)

func NewProfileOptionResource() resource.Resource {
	return &ProfileOptionResource{}
}

// ProfileOptionResource manages a single option of a ControlD profile. Options
// always exist on a profile, so Create and Update both call
// UpdateProfilesOption, and Delete disables the option rather than removing
// anything. The ControlD API has no endpoint to read back a profile's current
// option values, so Read keeps the last applied state.
type ProfileOptionResource struct {
	client *controld.API
}

type ProfileOptionResourceModel struct {
	ID        types.String `tfsdk:"id"`
	ProfileID types.String `tfsdk:"profile_id"`
	Name      types.String `tfsdk:"name"`
	Status    types.Bool   `tfsdk:"status"`
	Value     types.String `tfsdk:"value"`
}

func (r *ProfileOptionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_profile_option"
}

func (r *ProfileOptionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a single option of a ControlD profile (for example `safesearch` or `ttl_blck`). Use the `controld_profile_options` data source to list the available options. Options always exist on a profile, so deleting this resource disables the option. The ControlD API cannot read back a profile's option values, so changes made outside Terraform are not detected.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier of this resource, in the form `profile_id/name`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"profile_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The identifier of the profile the option belongs to. Changing this forces a new resource to be created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The option name (PK), e.g. `safesearch`. Changing this forces a new resource to be created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether the option is enabled.",
			},
			"value": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The value for options that take one (`field` and `dropdown` types), e.g. `\"30\"` for `ttl_blck` or `\"0.7\"` for `ai_malware`. Omit it for `toggle` options.",
			},
		},
	}
}

func (r *ProfileOptionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client, ok := configureClient(req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	r.client = client
}

func (r *ProfileOptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ProfileOptionResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyOption(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ProfileOptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ProfileOptionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API cannot read back a profile's option values; keep the state as is.
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ProfileOptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ProfileOptionResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyOption(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ProfileOptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ProfileOptionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.UpdateProfilesOption(ctx, controld.UpdateProfilesOption{
		ProfileID: data.ProfileID.ValueString(),
		Name:      data.Name.ValueString(),
		Status:    controld.IntBool(false),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to Disable Profile Option", err.Error())
		return
	}
}

// ImportState accepts an identifier of the form "profile_id/name". Because the
// API cannot read option values, status and value are set from configuration on
// the next apply.
func (r *ProfileOptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	profileID, name, ok := strings.Cut(req.ID, "/")
	if !ok || profileID == "" || name == "" {
		resp.Diagnostics.AddError("Invalid Import Identifier", fmt.Sprintf("Expected `profile_id/name`, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("profile_id"), profileID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("status"), false)...)
}

func (r *ProfileOptionResource) applyOption(ctx context.Context, data *ProfileOptionResourceModel, diags *diag.Diagnostics) {
	params := controld.UpdateProfilesOption{
		ProfileID: data.ProfileID.ValueString(),
		Name:      data.Name.ValueString(),
		Status:    controld.IntBool(data.Status.ValueBool()),
	}
	if !data.Value.IsNull() && !data.Value.IsUnknown() {
		v := data.Value.ValueString()
		params.Value = &v
	}

	if _, err := r.client.UpdateProfilesOption(ctx, params); err != nil {
		diags.AddError("Unable to Update Profile Option", err.Error())
		return
	}

	data.ID = types.StringValue(data.ProfileID.ValueString() + "/" + data.Name.ValueString())
}
