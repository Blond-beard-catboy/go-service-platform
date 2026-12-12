# Product brief — Go Service Platform

## Executive summary

Go Service Platform is a self-service starter platform for teams building Go microservices. It packages the repeatable service foundation — code layout, HTTP server, configuration, PostgreSQL, structured logs, metrics, container build, deployment manifests, dashboard provisioning and CI checks — into a CLI workflow.

## Customer problem

In an organization with several product teams and many services, each team may independently recreate:

- HTTP service layout and configuration conventions;
- PostgreSQL connection and migration wiring;
- Dockerfile and local development environment;
- CI quality gates and test database;
- Kubernetes Deployment, Service, Secret and persistent database manifests;
- health checks, structured logs, metrics, dashboard and alert conventions.

This creates duplicated engineering effort, inconsistent operations and slower time-to-first-deploy. This is a product hypothesis until interviews and a measured before/after experiment confirm frequency and impact.

## Target customers and users

- Economic buyers: CTO, Head of Engineering, Head of Platform Engineering.
- Internal champions: Platform Engineering lead, SRE lead, engineering managers.
- Daily users: backend developers creating Go services; DevOps/SRE maintain platform modules.

Initial ideal customer profile: a product organization with multiple teams and at least several Go services, where teams currently own repeated service bootstrap and deployment work.

## Value proposition

A developer should be able to create a service with one CLI command and receive a coherent, testable starting point. Teams spend less time wiring infrastructure and more time on domain functionality. Common defaults reduce avoidable configuration drift.

The MVP is not a hosted service and does not promise zero-configuration production deployment. It generates source and deployment assets that a team can review and adapt.

## MVP user journey

1. A developer installs the platform CLI.
2. The developer runs `platform create service <name> --module <path> --output-dir <path>`.
3. The CLI generates an independent Go module with tests, Docker Compose, Kubernetes assets, Prometheus metrics/alerts, Alloy-to-Loki log collection, Grafana datasources/dashboard and CI workflow.
4. The developer starts it locally, verifies readiness and creates a sample record.
5. The developer builds and deploys it to a local Kubernetes cluster.
6. Metrics are scraped, Grafana has a service dashboard, and application logs are available as structured container logs.
7. The service can be moved to its own Git repository and developed independently.

## Scope

Included:
- one Go service template;
- CLI create-service command;
- PostgreSQL integration and isolated integration test;
- structured JSON logging, Prometheus request metrics and health/readiness endpoints;
- Docker Compose local environment;
- Kubernetes/Kustomize deployment assets;
- Prometheus metrics and baseline alert rules;
- Loki + Alloy log collection in Compose and namespace-scoped Kubernetes RBAC;
- Grafana Prometheus/Loki datasources and a seven-panel service dashboard;
- CI workflow with tests and container build;
- second generated service as acceptance example.

Not included:
- central control plane or hosted portal;
- automatic GitHub repository creation or push;
- cloud credentials, production secret management or cluster provisioning;
- multi-language templates;
- policy-as-code, service catalog, golden-path analytics or enterprise RBAC.

## Success measures

Primary:
- Time to first successful local run.
- Time to first successful Kubernetes deployment.
- Number of manual setup actions.
- Time required to obtain health, metrics and a dashboard.
- Number of template-generated configuration defects found during acceptance.

Secondary:
- Number of independent services using the template.
- Percentage of generated service changes that can be upgraded from shared template changes.
- Developer satisfaction from a short structured usability test.

## Economic model

Annual engineering capacity potentially released:

`new services per year × measured bootstrap hours avoided per service`.

Illustrative scenario only: 5 teams × 4 services/team/year × 8 hours avoided = 160 hours/year. This is not a measured result and must not be presented as realized savings. Convert hours into financial value only with the organization's fully-loaded engineering cost and a credible account of how the released capacity is used.

## Product risks and mitigations

- Template coupling: keep generated service independent and test it separately.
- Over-standardization: allow explicit escape hatches and keep the template small.
- Stale dependencies: pin dependencies and review template updates.
- Secret leakage: do not generate or commit real credentials; use local-only placeholders.
- Platform friction: measure developer time and feedback, not only number of generated files.
