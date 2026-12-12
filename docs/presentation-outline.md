# Go Service Platform — presentation outline

**Format:** 8–10 minutes, 8 slides plus a live demo.
**Audience:** CTO / Head of Engineering / Platform Engineering lead / backend and DevOps engineers.

## Slide 1 — The problem: repeated service setup

In a multi-team product organization, every new Go service may require teams to recreate an HTTP skeleton, configuration, PostgreSQL wiring, Docker build, CI, Kubernetes deployment, health checks, metrics, dashboards and log collection.

This creates duplicated engineering effort, inconsistent defaults and a slower path from an idea to the first deployed service.

**Important:** present the “5 teams / 15 services” scenario as an illustrative target-customer scenario unless validated by an actual interview.

## Slide 2 — Who experiences the problem

- Daily users: backend developers creating Go services.
- Maintainers: Platform Engineering, DevOps and SRE.
- Economic buyers: CTO, Head of Engineering, Head of Platform Engineering.

The product is most relevant to organizations with several teams that repeatedly bootstrap and operate Go services.

## Slide 3 — The product

**Go Service Platform** is a self-service starter platform for consistent Go microservices.

A developer invokes one command and receives an independent, testable service with a documented path from local run to Kubernetes deployment and observability.

```bash
platform create service payments \
  --module github.com/acme/payments \
  --output-dir ./services/payments
```

## Slide 4 — What the platform generates

- Go service: HTTP API, configuration, PostgreSQL adapter, JSON logging, health/readiness and Prometheus metrics.
- Delivery: Dockerfile, Docker Compose, GitHub Actions workflow and Kustomize manifests.
- Operations: Prometheus alerts, Loki, Alloy, Grafana datasources and a seven-panel dashboard.
- Safety defaults: no overwrite of a non-empty output directory, local-only credentials, restricted Docker socket proxy, namespace-scoped Kubernetes RBAC.

## Slide 5 — Architecture and golden path

```text
Developer
   |
   v
platform CLI
   |
   v
Embedded Go service template
   |
   +--> independent Go module + tests
   +--> Docker Compose + Kubernetes/Kustomize
   +--> CI workflow
   +--> Prometheus + Grafana
   +--> Alloy --> Loki
   |
   v
First deploy with standard health, metrics and logs
```

The generated service is independent. The platform is not a central runtime control plane; it is a CLI and versioned golden template in this MVP.

## Slide 6 — Live demo

1. Show `platform version` and `platform help`.
2. Generate a service that is not the original Travel Agency application.
3. Run Go tests and build a container.
4. Start the generated service and PostgreSQL with Compose.
5. Create a record through the API and show that it persists.
6. Open Prometheus and show the API/Alloy targets.
7. Open Grafana and show request, latency, runtime and log panels.
8. Show the same independently generated service running in Minikube.

Use [demo-script.md](demo-script.md) for the exact commands.

## Slide 7 — Evidence from the MVP

The prototype was tested on a second independent service, `notifications`.

- Platform CLI tests, race detector, `go vet` and formatting checks pass.
- Generated service tests include a PostgreSQL integration test using an isolated temporary schema.
- Compose smoke test verifies API, PostgreSQL persistence, three Prometheus targets, four alert rules and a request log in Loki.
- Minikube smoke test verifies API, database persistence, Prometheus/Loki/Grafana readiness, targets and log collection.
- Alloy has access only to pods and pod logs in its own Kubernetes namespace.
- The generated dashboard has seven panels in Compose and Kubernetes.

Do not claim a green GitHub-hosted CI run for this revision until the separate GitHub repository is created and the workflow has run there.

## Slide 8 — Business value and how it will be proven

The expected value is less duplicated setup work and a shorter time-to-first-deploy, not “more dashboards”.

Measure a manual baseline and a platform-generated service under the same conditions:

- elapsed time to first successful deploy;
- number of manual setup actions;
- time to PostgreSQL, CI and monitoring readiness;
- configuration defects;
- developer feedback.

Run at least three repetitions per path. Record actual times and avoid filling the baseline with estimates.

Illustrative financial model:

`new services/year × measured bootstrap hours avoided/service × fully-loaded engineering cost/hour`

This is a calculation model, not an already-realised saving.

## Slide 9 — MVP boundaries and roadmap

Today:
- Go-only scaffolder;
- one versioned golden template;
- CLI generation;
- Compose and local Kubernetes deployment;
- standard observability and CI assets.

Next:
- validate the problem with engineering teams;
- measure manual versus generated setup time;
- improve template versioning and upgrade strategy;
- publish a separate GitHub repository and run hosted CI;
- add policy checks / service catalog only if interviews show the need.

The MVP does not yet include a hosted portal, automated repository creation, cloud provisioning, production secret management, enterprise RBAC or external alert delivery.

## Closing statement

> I built a working prototype of a self-service Go service platform. It generates an independent microservice with standard tests, CI, deployment and observability defaults. I validated the golden path on a second service in Docker Compose and Kubernetes. The next step is to measure the reduction in setup effort with real engineering teams rather than claiming unverified savings.
