#!/usr/bin/env bash
set -euo pipefail

project_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
config_root="${XDG_CONFIG_HOME:-${HOME}/.config}/os-bench"

mkdir -p "$config_root/data" "$config_root/logs" "$project_root/tmp"
[[ -f "$config_root/settings.json" ]] || cp "$project_root/config/example/settings.example.json" "$config_root/settings.json"
ln -sfn "$config_root" "$project_root/tmp/config"

printf "%s config link: %s -> %s\n" "os-bench" "$project_root/tmp/config" "$config_root"
