resource "immich_tag" "vacation" {
  name = "Vacation"
}

resource "immich_tag_asset" "vacation" {
  for_each = toset(var.asset_ids)

  tag_id   = immich_tag.vacation.id
  asset_id = each.value
}
