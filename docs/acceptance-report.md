# MVP acceptance report

**Date:** 2026-12-11
**Project:** Go Service Platform 0.1.0
**Environment:** Ubuntu 26.04, Go 1.25, Docker Compose, Minikube / Kubernetes v1.34.0

## Result

The technical MVP was generated and exercised on a second, independent service named `notifications`. The service was not copied from the original Travel Agency application: it was produced by `platform create service` from the embedded golden template.

## Checks passed

| Area | Evidence | Result |
|---|---|---|
| Platform CLI | Build, version, help, create command, input validation and no-overwrite tests | PASS |
| Platform Go quality | `go test -race -count=1 ./...`, `go vet ./...`, `gofmt` | PASS |
| Generated service | Independent Go module; HTTP handler tests; PostgreSQL integration test against a dedicated DB/schema | PASS |
| Dependency reproducibility | Generated `go.mod` and `go.sum`; Docker build succeeds without running `go mod tidy` first | PASS |
| Compose deployment | API, PostgreSQL, Prometheus, Loki, Alloy, Grafana and restricted Docker Socket Proxy | PASS |
| Compose smoke | Health/readiness, API, record persistence, metrics, three Prometheus targets, four alert rules and Loki query for an API request log | PASS |
| Alloy config | Compose and Kubernetes Alloy configurations parsed by Alloy v1.20.1 | PASS |
| Grafana Compose | Prometheus + Loki datasources; service dashboard with 7 panels, including logs | PASS |
| Kubernetes manifests | Kustomize render | PASS |
| Minikube deployment | API, PostgreSQL, Prometheus, Loki, Alloy and Grafana rolled out in namespace `notifications`; PostgreSQL and Loki PVCs Bound | PASS |
| Kubernetes smoke | API/readiness, Prometheus/Loki/Grafana, scrape targets, record persistence and API log query in Loki | PASS |
| Kubernetes Grafana | Prometheus + Loki datasources; dashboard with 7 panels, including logs | PASS |
| Kubernetes RBAC | Alloy can read pods and pod logs in `notifications`; cannot list Nodes or pods in `kube-system` | PASS |

Prometheus targets in both environments were `api=UP`, `prometheus=UP`, `alloy=UP`. The four generated alert rules were present and `inactive` under normal test conditions. The service dashboard contains the same 7 panels in Compose and Kubernetes.

The Compose smoke script is:

```bash
cd examples/notifications
API_URL=http://127.0.0.1:8081 \
PROMETHEUS_URL=http://127.0.0.1:9091 \
LOKI_URL=http://127.0.0.1:3102 \
ALLOY_URL=http://127.0.0.1:12346 \
GRAFANA_URL=http://127.0.0.1:3031 \
./scripts/smoke-test.sh
```

The Kubernetes smoke script is:

```bash
cd examples/notifications
API_URL=http://$(minikube ip):30081 \
PROMETHEUS_URL=http://$(minikube ip):30090 \
LOKI_URL=http://$(minikube ip):30100 \
GRAFANA_URL=http://$(minikube ip):30301 \
./scripts/kubernetes-smoke-test.sh
```

## Not yet independently verified

1. **GitHub-hosted Actions run:** the workflow is in the project, and the equivalent Go tests, generated service checks, Compose/Kustomize validation and Docker build were run locally. A live GitHub run requires creating the separate GitHub repository and pushing an approved commit. No commit or push was made.
2. **Business impact:** the business problem and KPI experiment are documented, but no external customer interviews or manual-vs-platform time study have been performed. Do not claim a realised number of hours or financial savings.
3. **Production readiness:** this is a local MVP. It does not create GitHub repositories, provision cloud infrastructure, manage production secrets, configure TLS/Ingress, set up backups, or deliver alert notifications to an external channel.

## Interpretation

The technical claim supported by this run is:

> A developer can generate an independent Go service from the platform CLI, run its tests and container build without manually wiring the infrastructure, deploy it into a local Kubernetes namespace, and obtain health checks, metrics, a Grafana dashboard and centralised logs through the generated defaults.

The commercial claim — how many hours or how much money this saves for a real engineering organisation — remains a hypothesis until the baseline experiment and customer interviews are completed.
