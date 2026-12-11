#!/usr/bin/env bash
# Packages the chart with the given versions and operator image tag, for publishing as an OCI
# artifact. Works on a copy: Chart.yaml and values.yaml in git stay as they are, deployments
# following git tags set the image themselves. Used by build.yaml.
set -euo pipefail

if [ $# -ne 4 ]; then
  echo "usage: $0 <chart version> <app version> <image tag> <output directory>" >&2
  exit 2
fi
version=$1 app_version=$2 tag=$3 out=$4

chart=$(cd "$(dirname "$0")/.." && pwd)/helm-chart/observability-operator
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

cp -R "$chart" "$work/chart"

values=$work/chart/values.yaml
# Only within the image: block, other images have a tag too.
image_block='/^image:$/,/^[^ #]/'
sed "${image_block} s|^\(  tag:\) .*|\1 \"${tag}\"|" "$values" >"$work/values.yaml"
if ! sed -n "${image_block} p" "$work/values.yaml" | grep -xF "  tag: \"${tag}\"" >/dev/null; then
  echo "image.tag not found in ${chart}/values.yaml" >&2
  exit 1
fi
cp "$work/values.yaml" "$values"

helm package "$work/chart" --version "$version" --app-version "$app_version" --destination "$out"
