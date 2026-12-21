resource "immich_shared_link" "example" {
  type      = "INDIVIDUAL"
  asset_ids = [var.first_asset_id]
}

resource "immich_shared_link_asset" "example" {
  for_each = toset(var.more_asset_ids)

  shared_link_id = immich_shared_link.example.id
  asset_id       = each.value
}
