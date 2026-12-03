terraform {
  required_providers {
    controld = {
      source = "baptistecdr/controld"
    }
    tailscale = {
      source = "tailscale/tailscale"
    }
  }
}

# Authenticate using CONTROLD_API_TOKEN and TAILSCALE_API_KEY.
provider "controld" {}

provider "tailscale" {
  tailnet = var.tailnet
}

variable "tailnet" {
  type        = string
  description = "The Tailscale tailnet to configure."
}

variable "use_doh" {
  type        = bool
  default     = true
  description = "Use DNS-over-HTTPS instead of the device's IPv4 and IPv6 addresses."
}

resource "controld_profile" "tailnet" {
  name = "Tailscale"
}

resource "controld_device" "tailnet" {
  name       = "Tailscale"
  profile_id = controld_profile.tailnet.id
  icon       = "router-tailscale"
}

# This manages the tailnet's complete global nameserver list.
resource "tailscale_dns_nameservers" "controld" {
  nameservers = var.use_doh ? [controld_device.tailnet.resolvers.doh] : concat(
    controld_device.tailnet.resolvers.v4,
    controld_device.tailnet.resolvers.v6,
  )

  lifecycle {
    precondition {
      condition = var.use_doh ? controld_device.tailnet.resolvers.doh != "" : length(concat(
        controld_device.tailnet.resolvers.v4,
        controld_device.tailnet.resolvers.v6,
      )) > 0
      error_message = "ControlD did not return any endpoints for the selected DNS transport."
    }
  }
}
