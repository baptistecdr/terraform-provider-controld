# ControlD as Tailscale global DNS

This example creates a ControlD profile and device, then uses the device's API-returned resolver endpoints as the tailnet's global nameservers. It requires a provider build/release containing the `resolvers` outputs.

Authenticate with `CONTROLD_API_TOKEN` and `TAILSCALE_API_KEY`, then set `tailnet` to your tailnet name. The Tailscale credentials must have permission to change DNS settings.

- **DoH (default):** `terraform apply -var='tailnet=example.com'` uses `resolvers.doh`.
- **IP addresses:** add `-var='use_doh=false'` to use `concat(resolvers.v4, resolvers.v6)` instead. Both lists may be empty if unavailable; the example rejects a completely empty result. Only use IPv6 resolvers if your clients have IPv6 connectivity. ControlD's legacy IPv4 availability and source-IP restrictions still apply.

Choose one transport, rather than applying separate resources for DoH and IP addresses. `tailscale_dns_nameservers` manages the **entire** global nameserver list, replacing any existing entries; deleting it clears that list. Review the plan before applying to a live tailnet.

In the Tailscale admin console, enable **Override DNS servers** if these global nameservers should take precedence over clients' local DNS settings. This example does not configure that preference or MagicDNS. See [Tailscale DNS documentation](https://tailscale.com/kb/1054/dns) for client and encrypted-DNS behavior.

For an existing ControlD device, use `data "controld_device"` and reference `data.controld_device.NAME.resolvers` instead. Each entry of `data.controld_devices.NAME.devices` also exposes the same object. The complete object contains `uid`, `doh`, `dot`, `v4`, and `v6`; missing address collections are empty lists, not synthesized addresses.
