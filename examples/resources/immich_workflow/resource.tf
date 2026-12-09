resource "immich_workflow" "example" {
  name        = "Tag new assets"
  description = "Runs when an asset is created"
  trigger     = "AssetCreate"
  enabled     = true
  logging     = true

  steps = [
    {
      method = "immich-plugin-core#filterFileName"
      config = jsonencode({
        pattern = "IMG_"
      })
    },
  ]
}
