data "controld_profile_options" "all" {}

output "profile_option_names" {
  value = [for o in data.controld_profile_options.all.options : o.name]
}
