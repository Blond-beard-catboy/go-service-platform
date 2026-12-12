# Product validation and acceptance plan

## Technical acceptance

- [ ] CLI builds and `platform version` / `platform help` work.
- [ ] Valid service name and module path generate a complete project.
- [ ] Invalid names and module paths are rejected.
- [ ] Non-empty output directories are never overwritten.
- [ ] Generated service passes gofmt, go vet and race-enabled tests.
- [ ] PostgreSQL integration test passes using a dedicated test database.
- [ ] Docker Compose validates, starts API and DB, and the smoke test passes.
- [ ] Health, readiness, business endpoint and Prometheus metrics respond.
- [ ] Grafana provisions a datasource and service dashboard automatically.
- [ ] Kustomize renders and Kubernetes rollouts/smoke tests pass.
- [ ] Generated service CI workflow contains PostgreSQL-backed tests and Docker build.

## Second-service validation

`examples/notifications` is generated from the same embedded template using the platform CLI. Do not copy the existing Travel Agency API. It must build and run as a separate Go module and expose its own deployment and observability assets.

Recreate it with:

```bash
make example
```

Then run the separate-module checks from `examples/notifications`.

## Business experiment

Compare a blank/manual service bootstrap with a platform-generated service. Use the same developer, machine, language, persistence choice and target environment. Define the start as "a developer receives the task" and the end as "service is deployed, passes smoke tests, and has logs/metrics visible."

Record:

| Measure | Manual baseline | Platform-generated |
|---|---:|---:|
| Elapsed time to first deploy | to measure | to measure |
| Number of manual setup actions | to count | to count |
| Time to working PostgreSQL | to measure | to measure |
| Time to CI green | to measure | to measure |
| Time to metrics/dashboard | to measure | to measure |
| Configuration defects found | to count | to count |

Do not fill baseline values from estimates. Run at least three repetitions if the result will be used as evidence in a presentation. Record machine/tool versions and whether the same operator performed both runs.

## Interview questions

1. How many Go services does the team create or maintain?
2. Which steps are repeated for every new service?
3. Who currently maintains Docker, CI, Kubernetes and observability conventions?
4. How long does a typical service take from repository creation to first deploy?
5. Which setup errors or production incidents recur across services?
6. Which generated defaults would the team keep, modify or reject?
7. What would stop the team from adopting this platform?

## Presentation narrative

1. Problem and target organization.
2. Current workflow and observed duplicated steps.
3. Proposed golden path and CLI demo.
4. Architecture and boundaries.
5. Live creation of a new service.
6. Independent second service validation.
7. Before/after measurements and caveats.
8. Risks, roadmap and adoption plan.
