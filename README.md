# Go Service Platform

**Самообслуживаемая платформа для создания Go-микросервисов с готовой инфраструктурой.**

Go Service Platform превращает повторяющуюся настройку нового сервиса в один воспроизводимый процесс. CLI генерирует независимый Go-проект с HTTP API, PostgreSQL, структурированными JSON-логами, метриками Prometheus, правилами алертинга, dashboard для Grafana, сбором логов через Alloy и Loki, конфигурацией Docker Compose, Kubernetes/Kustomize и GitHub Actions.

> **Гипотеза продукта:** команды тратят инженерное время на повторное создание одинаковой основы микросервисов. Платформа должна сократить время до первого развёртывания и уменьшить расхождения конфигураций. Экономия времени пока не заявляется как измеренный результат: её нужно подтвердить сравнением с ручной настройкой.

## Состав репозитория

- `cmd/platform` — CLI платформы.
- `internal/scaffold` — безопасный и воспроизводимый генератор проектов.
- `internal/scaffold/templates/go-service` — встроенный шаблон Go-сервиса.
- `examples/notifications` — независимый сервис, созданный генератором и используемый как проверочный пример.
- Стек наблюдаемости: Prometheus, правила алертинга, Grafana, Loki и Alloy.
- Для сбора Docker-логов используется ограниченный Docker Socket Proxy с отключёнными POST-запросами. В Kubernetes Alloy получает права только на чтение Pod и их логов в своём namespace.
- Каталог `docs/` содержит описание продукта, план проверки гипотезы, отчёт о тестировании и сценарий демонстрации.

Шаблоны встроены в бинарный файл через `go:embed`. Пользователю не нужно отдельно скачивать репозиторий с шаблонами.

## Требования

- Go 1.25 или новее.
- curl и jq для smoke-тестов.
- Docker Engine и Docker Compose v2.
- Minikube и kubectl для проверки Kubernetes.
- GitHub-репозиторий — если нужно запускать CI для сгенерированного сервиса.

## Сборка CLI платформы

Из корня репозитория:

```bash
go test -race -count=1 ./...
go vet ./...
go build -o ./bin/platform ./cmd/platform
./bin/platform version
./bin/platform help
```

Или через Makefile:

```bash
make test
make lint
make build
make smoke
```

Установка CLI:

```bash
go install ./cmd/platform
```

Убедись, что каталог `$(go env GOPATH)/bin` добавлен в переменную `PATH`.

## Создание нового сервиса

```bash
./bin/platform create service payments \
  --module github.com/your-org/payments \
  --output-dir ./services/payments
```

Команда проверяет имя сервиса и путь Go-модуля. Генератор не перезаписывает непустой каталог. Результат — независимый Go-модуль, который можно перенести в отдельный Git-репозиторий.

Пример структуры созданного проекта:

```text
payments/
├── cmd/api/
├── internal/
│   ├── config/
│   ├── domain/
│   ├── httpapi/
│   ├── platform/
│   └── postgres/
├── db/init.sql
├── deploy/
│   ├── grafana/
│   ├── kubernetes/
│   └── observability/
├── .github/workflows/ci.yml
├── Dockerfile
├── compose.yaml
├── Makefile
└── README.md
```

## Запуск демонстрационного сервиса

В репозитории уже есть пример `examples/notifications`. Чтобы сгенерировать ещё одну копию, не затрагивая проверочный пример:

```bash
make example
```

Чтобы запустить проверочный сервис:

```bash
cd examples/notifications
cp .env.example .env
docker compose up --build -d
```

Стандартные адреса из `.env.example`:

| Компонент | Адрес |
|---|---|
| API | http://127.0.0.1:8080 |
| Prometheus | http://127.0.0.1:9090 |
| Loki | http://127.0.0.1:3100 |
| Alloy readiness | http://127.0.0.1:12345/-/ready |
| Grafana | http://127.0.0.1:3000 |

Если эти порты заняты другим проектом, измени соответствующие host-порты в `.env`. Пароль Grafana хранится в локальном `.env` и не должен попадать в Git.

Проверка работающего стека:

```bash
API_URL=http://127.0.0.1:8080 \
PROMETHEUS_URL=http://127.0.0.1:9090 \
LOKI_URL=http://127.0.0.1:3100 \
ALLOY_URL=http://127.0.0.1:12345 \
GRAFANA_URL=http://127.0.0.1:3000 \
./scripts/smoke-test.sh
```

Полезные запросы к API:

```bash
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:8080/api/v1/info
curl -i http://127.0.0.1:8080/api/v1/records
curl -i http://127.0.0.1:8080/metrics
```

Создание тестовой записи:

```bash
curl -i -X POST http://127.0.0.1:8080/api/v1/records \
  -H 'Content-Type: application/json' \
  -d '{"name":"first notification"}'
```

Логи приложения:

```bash
docker compose logs -f api
```

Остановить контейнеры, сохранив данные:

```bash
docker compose down
```

Не используй `docker compose down -v`, если не собираешься удалять данные базы и историю мониторинга.

## Kubernetes и Minikube

Kustomize-манифесты создают namespace, PostgreSQL StatefulSet и PVC, API Deployment и Service, Prometheus, Loki, Alloy и Grafana. Grafana автоматически настраивает источники Prometheus и Loki и загружает dashboard из семи панелей. Alloy читает логи API и PostgreSQL только в namespace сервиса, используя ограниченную роль Kubernetes.

Перед применением манифестов собери и загрузи образ API, создай namespace и Secret. Используй собственные пароли — приведённые ниже значения предназначены только для одноразовой локальной лаборатории.

```bash
cd examples/notifications
minikube start --driver=docker
docker build -t notifications:local .
minikube image load notifications:local
kubectl apply -f deploy/kubernetes/namespace.yaml

kubectl create secret generic notifications-db -n notifications \
  --from-literal=username=notifications \
  --from-literal=password='change-this-local-password' \
  --from-literal=database=notifications \
  --from-literal=admin-password='change-this-grafana-password'

kubectl apply -k deploy/kubernetes
kubectl rollout status statefulset/notifications-postgres -n notifications
kubectl rollout status deployment/notifications-api -n notifications
kubectl rollout status deployment/notifications-prometheus -n notifications
kubectl rollout status deployment/notifications-loki -n notifications
kubectl rollout status deployment/notifications-alloy -n notifications
kubectl rollout status deployment/notifications-grafana -n notifications
./scripts/kubernetes-smoke-test.sh
```

Адреса сервисов:

- API: `http://$(minikube ip):30081`
- Prometheus: `http://$(minikube ip):30090`
- Loki: `http://$(minikube ip):30100`
- Grafana: `http://$(minikube ip):30301`

Alloy работает внутри namespace, а его метрики собирает Prometheus. NodePort в демонстрационном примере фиксированы: перед размещением нескольких сервисов в одном кластере измени порты, чтобы избежать конфликтов.

Удалить только демонстрационный namespace:

```bash
kubectl delete namespace notifications
```

Удаление namespace также удалит PVC PostgreSQL и демонстрационные данные. Для остановки примера не нужно удалять весь профиль Minikube.

## Проверка платформы

```bash
make test
make lint
make smoke
```

Сгенерированный пример — независимый Go-модуль. Его проверки запускаются отдельно:

```bash
cd examples/notifications
go test -race -count=1 ./...
go vet ./...
docker compose config -q
kubectl kustomize deploy/kubernetes >/dev/null
```

Подробные результаты находятся в [отчёте приёмки](docs/acceptance-report.md), сценарий демонстрации — в [demo-script.md](docs/demo-script.md), план презентации — в [presentation-outline.md](docs/presentation-outline.md), а проверка бизнес-гипотезы — в [validation.md](docs/validation.md).

## Границы продукта

Это MVP-генератор Go-сервисов, а не готовая корпоративная Internal Developer Platform. Он не создаёт GitHub-репозитории, не настраивает облачные учётные данные, не разворачивает общие Kubernetes-кластеры, не публикует образы в registry и не управляет production-секретами. Пользователь самостоятельно выбирает или создаёт Git-репозиторий и настраивает доступы. Платформа стандартизирует исходный код сервиса и инфраструктурные файлы.

## Репозиторий

Основной репозиторий платформы: [Blond-beard-catboy/go-service-platform](https://github.com/Blond-beard-catboy/go-service-platform).

Проверочный сервис `examples/notifications` остаётся частью этого репозитория как воспроизводимый пример результата генерации. Любой новый сервис, созданный CLI, можно перенести в собственный Git-репозиторий.
