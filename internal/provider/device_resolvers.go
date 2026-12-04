// Copyright (c) baptistecdr
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"net"

	controld "github.com/baptistecdr/controld-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var deviceResolverAttributeTypes = map[string]attr.Type{
	"uid": types.StringType,
	"doh": types.StringType,
	"dot": types.StringType,
	"v4":  types.ListType{ElemType: types.StringType},
	"v6":  types.ListType{ElemType: types.StringType},
}

const deviceResolversDescription = "DNS resolver endpoints returned by ControlD. Unavailable IPv4 and IPv6 addresses are represented as empty lists."

func deviceResolversResourceAttribute() resourceschema.SingleNestedAttribute {
	return resourceschema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: deviceResolversDescription,
		Attributes: map[string]resourceschema.Attribute{
			"uid": resourceschema.StringAttribute{Computed: true, MarkdownDescription: "The resolver identifier."},
			"doh": resourceschema.StringAttribute{Computed: true, MarkdownDescription: "The DNS-over-HTTPS resolver URL."},
			"dot": resourceschema.StringAttribute{Computed: true, MarkdownDescription: "The DNS-over-TLS resolver hostname."},
			"v4":  resourceschema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "The IPv4 resolver addresses, in API order."},
			"v6":  resourceschema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "The IPv6 resolver addresses, in API order."},
		},
	}
}

func deviceResolversDataSourceAttribute() datasourceschema.SingleNestedAttribute {
	return datasourceschema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: deviceResolversDescription,
		Attributes: map[string]datasourceschema.Attribute{
			"uid": datasourceschema.StringAttribute{Computed: true, MarkdownDescription: "The resolver identifier."},
			"doh": datasourceschema.StringAttribute{Computed: true, MarkdownDescription: "The DNS-over-HTTPS resolver URL."},
			"dot": datasourceschema.StringAttribute{Computed: true, MarkdownDescription: "The DNS-over-TLS resolver hostname."},
			"v4":  datasourceschema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "The IPv4 resolver addresses, in API order."},
			"v6":  datasourceschema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "The IPv6 resolver addresses, in API order."},
		},
	}
}

func deviceResolversValue(resolvers controld.Resolvers) types.Object {
	return types.ObjectValueMust(deviceResolverAttributeTypes, map[string]attr.Value{
		"uid": types.StringValue(resolvers.Uid),
		"doh": types.StringValue(resolvers.DoH),
		"dot": types.StringValue(resolvers.DoT),
		"v4":  resolverAddressesValue(resolvers.V4),
		"v6":  resolverAddressesValue(resolvers.V6),
	})
}

func resolverAddressesValue(addresses *[]net.IP) types.List {
	values := []attr.Value{}
	if addresses != nil {
		for _, address := range *addresses {
			values = append(values, types.StringValue(address.String()))
		}
	}
	return types.ListValueMust(types.StringType, values)
}
