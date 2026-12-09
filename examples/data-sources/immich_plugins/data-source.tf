data "immich_plugins" "all" {}

output "plugin_method_keys" {
  value = flatten([for p in data.immich_plugins.all.plugins : p.methods[*].key])
}
