# Observability Operator

A Kubernetes operator for multi-tenant clusters that send telemetry to Grafana Cloud. Tenants annotate their namespaces and pods; the operator creates the PodMonitors, a Prometheus per namespace, a trace collector per namespace and the fluentd rules that route logs to Loki. It collects from tenant workloads, not from the whole cluster.

Maturity: [Experimental](https://runetes.dev/#maturity). A community fork of [adevinta/observability-operator](https://github.com/adevinta/observability-operator).

![Simplified operator diagram](docs/images/simplified-diagram.png)

Destinations: metrics go to Grafana Cloud or any Prometheus remote write endpoint; logs go to Grafana Cloud Loki through your fluentd; traces go to Grafana Cloud only.

## Prerequisites

- [Prometheus Operator](https://github.com/prometheus-operator/prometheus-operator) and the [Vertical Pod Autoscaler](https://github.com/kubernetes/autoscaler) CRDs (required even with VPA support off).
- For logs: [Kube Fluentd Operator](https://github.com/vmware/kube-fluentd-operator) or your own fluentd.
- A Grafana Cloud organization with a stack, a token that can list stacks, read their connections and write metrics, and a token that can write traces.
- Docker with Buildx, Helm and a registry your cluster can pull from.

## Install

There is no release and no image or chart you can pull anonymously. Build from a clone:

```bash
git clone https://github.com/runetes/observability-operator.git
cd observability-operator
docker buildx build --platform linux/amd64,linux/arm64 \
  -t registry.example.com/observability-operator:dev --push .
```

The chart cannot set your Grafana Cloud organization, and the operator defaults to `runetes`. In `helm-chart/observability-operator/templates/deployment.yaml`, add this line under `args:` with your organization slug:

```yaml
          - -grafana-cloud-organization-name=my-org
```

Create the namespaces and secrets. The metrics token must exist in both the operator and the Prometheus namespace:

```bash
kubectl create namespace observability-operator
kubectl create namespace platform-services
kubectl create namespace observability
kubectl -n observability-operator create secret generic \
  observability-operator-grafana-cloud-credentials \
  --from-literal=grafana-cloud-api-key="$GRAFANA_CLOUD_TOKEN" \
  --from-literal=grafana-cloud-traces-token="$GRAFANA_CLOUD_TRACES_TOKEN"
kubectl -n platform-services create secret generic \
  observability-operator-grafana-cloud-credentials \
  --from-literal=grafana-cloud-api-key="$GRAFANA_CLOUD_TOKEN"
```

The chart's ClusterRole lacks `watch` on namespaces. Grant it:

```bash
kubectl create clusterrole observability-operator-namespace-watch --verb=watch --resource=namespaces
kubectl create clusterrolebinding observability-operator-namespace-watch \
  --clusterrole=observability-operator-namespace-watch \
  --serviceaccount=observability-operator:observability-operator
```

Save as `my-values.yaml`. `clusterDomain` prefixes every annotation and label key the operator reads; the two settings marked "required" work around bugs listed below.

```yaml
image:
  registry: registry.example.com
  repository: observability-operator
  tag: dev
clusterName: prod-eu
region: eu-west-1
clusterDomain: example.com
roleARN: ""
filtering:
  excludeLabels: [none-excluded]      # required
  excludeNamespaces: [observability]
prometheus:
  extraScrapingConfiguration:
    monitoringTarget:
      name: cluster-ingress-prometheus-metrics   # required
```

```bash
helm upgrade --install observability-operator ./helm-chart/observability-operator \
  -n observability-operator -f my-values.yaml
```

## Example

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: team-a
  labels:
    name: team-a        # lets the tenant Prometheus load its PrometheusRules
  annotations:
    grafanacloud.example.com/stack-name: mystack   # comma-separated for several
    grafanacloud.example.com/traces: enabled
```

Then set `prometheus.io/scrape: "true"` (and optionally `prometheus.io/port`, `prometheus.io/path`) on the pod template of a Deployment, StatefulSet, DaemonSet or Argo Rollout in `team-a`. The operator creates a PodMonitor named after the workload, a Prometheus `team-a` in `platform-services`, and an Alloy collector. Send OTLP to `otelcol-team-a.observability.svc.cluster.local`, port 4317 (gRPC) or 4318 (HTTP).

## Configure

| Chart value | Default | Effect |
|---|---|---|
| `clusterName`, `clusterDomain` | `CHANGEME` | `cluster` label, and prefix of the keys. |
| `region` | `eu-west-1` | `region` label. |
| `enableGrafanaCloud` | `true` | Remote write of metrics to Grafana Cloud. |
| `namespaces.prometheusNamespace.name`, `.tracesNamespace.name` | `platform-services`, `observability` | Where Prometheus and collectors run. |
| `filtering.excludeLabels`, `.excludeNamespaces` | `[]` | `app` label values and namespaces to skip. |
| `grafanacloud.configmap.{namespace,name,lokikey}` | unset | Where to write the fluentd Loki rules. Without it, no log routing. |
| `enableSelfVpa`, `enableVpa` | `true`, `false` | VPA for the operator, and for tenant Prometheus and collectors. |

Custom remote write, relabel rules, Alertmanager and log setup are on [the site](https://observability-operator.runetes.dev/#tenant).

## Check and troubleshoot

```bash
kubectl -n observability-operator logs deploy/observability-operator
kubectl -n team-a get podmonitor
kubectl -n platform-services get prometheus team-a
kubectl -n observability get deploy,svc,networkpolicy
```

Then query `up{account="team-a"}` in your stack. The operator serves `podmonitor_errors` and `prometheus_errors` on port 8080.

| You see | Likely cause |
|---|---|
| `missing GRAFANA_CLOUD_TOKEN env variable` | A token is not set. Both are required, even without traces. |
| `unable to create grafana stacks reconciler` | Wrong token or organization slug. |
| `The secret is needed to configure the remote write` | The credentials Secret is missing from the Prometheus namespace. |
| `.../stack-name is not set` | A namespace with scraped pods names no stack. |
| `namespaces is forbidden` | The ClusterRoleBinding above is missing. |

## Known limitations

- With no excluded `app` label, workloads without an `app` label are not scraped and no collector is created. For traces the exclusion is a substring match.
- Without a monitoring target name, reconciliation stops on an invalid Secret name.
- Every PodMonitor in the cluster gets the operator's finalizer. After uninstalling, deleting one hangs until you remove it.
- A PodMonitor you wrote with the same name as a scraped workload is overwritten.
- The `grafanacloud.<domain>/metrics: disabled` namespace label does not stop scraping.
- The remote write and Alertmanager annotations accept objects from other namespaces: restrict who can annotate namespaces.
- The collector image, resources and sampling (all error traces, 10% of others) are compiled in.
- Run one replica: leader election has no RBAC for Leases.

## Documentation

<https://observability-operator.runetes.dev/>, built from [`site/`](site/), lists every flag and annotation.
In this repository: [quickstart](docs/README.md), [administrators](docs/administrators/README.md), [development](docs/development/README.md).

## Develop

```bash
go test ./...
helm template ./helm-chart/observability-operator
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE-CONTRIBUTIONS.md](CODE-CONTRIBUTIONS.md).

## Licence

[MIT](LICENSE), copyright Adevinta.
