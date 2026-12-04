// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net"
	"testing"

	controld "github.com/baptistecdr/controld-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDeviceResolvers(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name           string
		v4, v6         *[]net.IP
		wantV4, wantV6 []attr.Value
	}{
		{
			name:   "dual stack",
			v4:     &[]net.IP{net.ParseIP("192.0.2.1"), net.ParseIP("192.0.2.2")},
			v6:     &[]net.IP{net.ParseIP("2001:db8:0:0::1"), net.ParseIP("2001:db8::2")},
			wantV4: []attr.Value{types.StringValue("192.0.2.1"), types.StringValue("192.0.2.2")},
			wantV6: []attr.Value{types.StringValue("2001:db8::1"), types.StringValue("2001:db8::2")},
		},
		{
			name:   "IPv4 only",
			v4:     &[]net.IP{net.ParseIP("192.0.2.1")},
			wantV4: []attr.Value{types.StringValue("192.0.2.1")},
		},
		{
			name:   "IPv6 only",
			v6:     &[]net.IP{net.ParseIP("2001:db8::1")},
			wantV6: []attr.Value{types.StringValue("2001:db8::1")},
		},
		{name: "omitted addresses"},
		{name: "explicit empty addresses", v4: &[]net.IP{}, v6: &[]net.IP{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			device := controld.Device{Resolvers: controld.Resolvers{
				Uid: "resolver-uid", DoH: "https://dns.controld.com/device-id", DoT: "device-id.dns.controld.com",
				V4: tc.v4, V6: tc.v6,
			}}
			want := types.ObjectValueMust(deviceResolverAttributeTypes, map[string]attr.Value{
				"uid": types.StringValue(device.Resolvers.Uid),
				"doh": types.StringValue(device.Resolvers.DoH),
				"dot": types.StringValue(device.Resolvers.DoT),
				"v4":  types.ListValueMust(types.StringType, tc.wantV4),
				"v6":  types.ListValueMust(types.StringType, tc.wantV6),
			})
			if got := deviceResolversValue(device.Resolvers); !got.Equal(want) {
				t.Fatalf("resolvers = %s, want %s", got, want)
			}

			// Exercise each model and its schema, including replacing stale values
			// after a refresh with missing address collections.
			r := &DeviceResource{}
			resourceModel := DeviceResourceModel{Resolvers: types.ObjectUnknown(deviceResolverAttributeTypes)}
			r.updateModelFromDevice(&resourceModel, device)
			if !resourceModel.Resolvers.Equal(want) {
				t.Fatal("resource did not copy resolver values")
			}
			var resourceSchema resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &resourceSchema)
			resourceState := tfsdk.State{Schema: resourceSchema.Schema}
			if diags := resourceState.Set(ctx, &resourceModel); diags.HasError() {
				t.Fatalf("resource state: %v", diags)
			}
			device.Resolvers.V4, device.Resolvers.V6 = nil, nil
			r.updateModelFromDevice(&resourceModel, device)
			for _, family := range []string{"v4", "v6"} {
				if !resourceModel.Resolvers.Attributes()[family].Equal(types.ListValueMust(types.StringType, nil)) {
					t.Fatalf("refresh retained stale %s addresses", family)
				}
			}
			device.Resolvers.V4, device.Resolvers.V6 = tc.v4, tc.v6

			model := deviceToDataSourceModel(device)
			if !model.Resolvers.Equal(want) {
				t.Fatal("data source did not copy resolver values")
			}
			var singleSchema datasource.SchemaResponse
			(&DeviceDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &singleSchema)
			singleState := tfsdk.State{Schema: singleSchema.Schema}
			if diags := singleState.Set(ctx, &model); diags.HasError() {
				t.Fatalf("singular data source state: %v", diags)
			}
			var pluralSchema datasource.SchemaResponse
			(&DevicesDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &pluralSchema)
			pluralState := tfsdk.State{Schema: pluralSchema.Schema}
			pluralModel := DevicesDataSourceModel{ID: types.StringValue("devices"), Devices: []DeviceDataSourceModel{model}}
			if diags := pluralState.Set(ctx, &pluralModel); diags.HasError() {
				t.Fatalf("plural data source state: %v", diags)
			}
		})
	}
}
