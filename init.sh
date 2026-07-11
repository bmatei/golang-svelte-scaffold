#!/usr/bin/env bash


PLACEHOLDER="golang-svelte-scaffold"

default_name="$(basename "$PWD")"
printf 'Go module name [%s]: ' "$default_name"
if ! read -r module_name; then
  module_name=""
fi
module_name="${module_name:-$default_name}"

if [ -z "$module_name" ] || [ "$module_name" = "$PLACEHOLDER" ]; then
  echo "init.sh: refusing to use an empty or placeholder module name ('$module_name')" >&2
  exit 1
fi


if ! go mod edit -module "$module_name"; then
  echo "init.sh: 'go mod edit -module $module_name' failed" >&2
  exit 1
fi

go_files="$(find . -name '*.go' -not -path './frontend/*')"
if [ -n "$go_files" ]; then
  if ! printf '%s\n' "$go_files" | xargs perl -i -pe "s|${PLACEHOLDER}/|${module_name}/|g"; then
    echo "init.sh: rewriting import paths failed" >&2
    exit 1
  fi
fi

cat <<EOF

Module renamed to '$module_name'.

Next steps (installs the Swagger CLI, then generates docs + builds everything):

    go install github.com/swaggo/swag/cmd/swag@v1.16.6 && make build

Then copy sample.env to .env and fill it in. See README.md.
EOF
