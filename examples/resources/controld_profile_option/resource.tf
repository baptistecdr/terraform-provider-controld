resource "controld_profile" "home" {
  name = "home"
}

# Toggle option
resource "controld_profile_option" "safesearch" {
  profile_id = controld_profile.home.id
  name       = "safesearch"
  status     = true
}

# Option with a value
resource "controld_profile_option" "block_ttl" {
  profile_id = controld_profile.home.id
  name       = "ttl_blck"
  status     = true
  value      = "30"
}
