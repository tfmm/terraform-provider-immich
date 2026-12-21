resource "immich_user_preferences" "example" {
  user_id = immich_user.example.id

  memories_enabled           = false
  albums_default_asset_order = "desc"
  email_notifications_album_invite = true
}
