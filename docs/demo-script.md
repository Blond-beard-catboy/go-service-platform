# Live demo — Go Service Platform

**Suggested duration:** 5–7 minutes.
**Repository:** run commands from the platform root directory.

## 1. Show the platform CLI

```bash
go build -o ./bin/platform ./cmd/platform
./bin/platform version
./bin/platform help
```

Say: “The CLI generates an independent Go module from an embedded, versioned template. The developer does not have to clone or copy the Travel Agency example.”

## 2. Generate a new service

```bash
./bin/platform create service inventory \
  --module example.com/acme/inventory \
  --output-dir ./dist/inventory-demo
```

Then show the generated structure:

```bash
find ./dist/inventory-demo -maxdepth 3 -type f | sort | sed -n '1,100p'
```

The CLI refuses to overwrite a non-empty directory. Use a new output directory for each demo run.

## 3. Verify the generated service

```bash
cd ./dist/inventory-demo
go mod tidy
go test -race -count=1 ./...
go vet ./...
docker compose config -q
kubectl kustomize deploy/kubernetes >/dev/null
```

This shows the service is a separate Go module, not a copied business application.

## 4. Start the generated service

For a clean local environment, copy the example env file and ensure its host ports are free:

```bash
cp .env.example .env
```

If other local stacks are already using the default ports, set unique values in `.env`:

```dotenv
SERVICE_NAME=inventory
API_HOST_PORT=8083
POSTGRES_HOST_PORT=5434
PROMETHEUS_HOST_PORT=9093
LOKI_HOST_PORT=3103
ALLOY_HOST_PORT=12347
GRAFANA_HOST_PORT=3033
POSTGRES_USER=inventory
POSTGRES_PASSWORD=inventory-local-only
POSTGRES_DB=inventory
DATABASE_URL=postgres://inventory:inventory-local-only@db:5432/inventory?sslmode=disable
GRAFANA_ADMIN_PASSWORD=inventory-grafana-local-only
```

Start the service and check it:

```bash
docker compose up --build -d
API_URL=http://127.0.0.1:8083 \
PROMETHEUS_URL=http://127.0.0.1:9093 \
LOKI_URL=http://127.0.0.1:3103 \
ALLOY_URL=http://127.0.0.1:12347 \
GRAFANA_URL=http://127.0.0.1:3033 \
./scripts/smoke-test.sh
```

## 5. Show the product path

Create data through the generated API:

```bash
curl -i -X POST http://127.0.0.1:8083/api/v1/records \
  -H 'Content-Type: application/json' \
  -d '{"name":"demo record"}'
curl -fsS http://127.0.0.1:8083/api/v1/records
```

Open:
- Prometheus: `http://127.0.0.1:9093/targets`
- Grafana: `http://127.0.0.1:3033`
- Loki: `http://127.0.0.1:3103/ready`

Show the seven-panel service dashboard and the application-log panel. Grafana credentials come from the local `.env`.

## 6. Show the already-validated second service

The reference service is `examples/notifications`. On the development workstation its local stack uses:
- API: `http://127.0.0.1:8081`
- Prometheus: `http://127.0.0.1:9091`
- Loki: `http://127.0.0.1:3102`
- Alloy: `http://127.0.0.1:12346`
- Grafana: `http://127.0.0.1:3031`

It is also deployed in the Minikube namespace `notifications`:
- API: `http://$(minikube ip):30081`
- Prometheus: `http://$(minikube ip):30090`
- Loki: `http://$(minikube ip):30100`
- Grafana: `http://$(minikube ip):30301`

## 7. Finish with the business hypothesis

Say: “The technical golden path is demonstrated. The business hypothesis is that it reduces repeated bootstrap effort. I will not claim hours or money saved until I compare the same service task manually and through the platform, repeat the experiment and validate the pain with engineering teams.”

## Cleanup

Stop only the demo Compose project:

```bash
docker compose down
```

This preserves its volumes. Do not use `docker compose down -v` unless you intentionally want to delete that demo's database and monitoring history.

To remove the Minikube demonstration and its PVCs:

```bash
kubectl delete namespace inventory
```

Do not delete the `notifications` namespace unless you deliberately want to remove the already-deployed acceptance environment and its data.
