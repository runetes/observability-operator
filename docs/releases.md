# Releases and versions

Releases are git tags `vX.Y.Z` with a GitHub release.

## How a release is made

Tag by hand a commit of `main` that is already built:

```bash
git tag vX.Y.Z <commit> && git push origin vX.Y.Z
```

The `release` job of the `build` workflow then tags the commit's image `:X.Y.Z` (no `v`),
publishes the [chart](#chart) and creates the GitHub release with notes from the merged pull
requests. Other tags starting with `v` release nothing. There are no automatic releases.

Tag a commit that has `hack/package-chart.sh`: the workflow of an older one publishes no chart.

## Chart

Every release publishes the chart to `oci://ghcr.io/runetes/charts/observability-operator` as
version `X.Y.Z` (no `v`), running image `:X.Y.Z`. Releases up to `v0.1.0` have no chart.

```bash
helm install observability-operator oci://ghcr.io/runetes/charts/observability-operator \
  --version X.Y.Z --namespace observability-operator --create-namespace --values values.yaml
```

See [`values.yaml`](../helm-chart/observability-operator/values.yaml) for what to set, and the
[administrator documentation](./administrators/README.md) for what the cluster must provide.

Every `main` build also publishes version `0.0.0-latest`, overwritten each time, running the image
of its commit (its `appVersion`). Without `--version`, Helm picks the highest release and never
`0.0.0-latest`, which is a pre-release.

## Images

`ghcr.io/runetes/observability-operator` has, for every built commit, `:<commit sha>`; a released
commit also has `:X.Y.Z`. `:latest` is the last `main` build.
