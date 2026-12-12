# notifications

Сервис сгенерирован с помощью [Go Service Platform](https://github.com/Blond-beard-catboy/go-service-platform).

Пример Go-микросервиса с PostgreSQL, JSON-логированием, метриками Prometheus, Docker Compose, Kubernetes/Kustomize, Grafana, Loki, Alloy и GitHub Actions CI.

## Локальный запуск

Требования: Go 1.25+, Docker Engine, Docker Compose v2, curl и jq.

```bash
cp .env.example .env
docker compose up --build -d
./scripts/smoke-test.sh
```

Стандартные адреса:

| Компонент | Адрес |
|---|---|
| API | http://127.0.0.1:8080 |
| Prometheus | http://127.0.0.1:9090 |
| Grafana | http://127.0.0.1:3000 |
| Loki | http://127.0.0.1:3100 |
| Alloy readiness | http://127.0.0.1:12345/-/ready |

Для Grafana используется пользователь `admin` и значение `GRAFANA_ADMIN_PASSWORD` из локального `.env`. Не коммить `.env`. Если порты заняты другими приложениями, измени host-порты в этом файле.

## HTTP API

| Метод | Endpoint | Назначение |
|---|---|---|
| GET | `/healthz` | Проверка жизнеспособности процесса |
| GET | `/readyz` | Готовность и подключение к PostgreSQL |
| GET | `/api/v1/info` | Информация о сервисе |
| GET | `/api/v1/records` | Получение списка записей |
| POST | `/api/v1/records` | Создание записи |
| GET | `/metrics` | Метрики Prometheus |

Примеры запросов:

```bash
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:8080/api/v1/info
curl -i http://127.0.0.1:8080/api/v1/records

curl -i -X POST http://127.0.0.1:8080/api/v1/records \
  -H 'Content-Type: application/json' \
  -d '{"name":"first notification"}'

curl -i http://127.0.0.1:8080/metrics
```

Маршрут `/` не является веб-страницей: проект представляет собой backend API. Для проверки используй перечисленные endpoints.

Логи приложения:

```bash
docker compose logs -f api
```

## Тесты и проверки

```bash
make test
make lint
go test -race -count=1 ./...
go vet ./...
docker compose config -q
kubectl kustomize deploy/kubernetes >/dev/null
```

Интеграционный тест PostgreSQL использует `TEST_DATABASE_URL` и создаёт/удаляет собственную временную схему. Используй выделенную тестовую базу данных.

## Kubernetes и Minikube

Сначала собери образ API, загрузи его в Minikube, создай namespace и Secret:

```bash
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

NodePort демонстрационного Minikube:

| Компонент | Адрес |
|---|---|
| API | `http://$(minikube ip):30081` |
| Prometheus | `http://$(minikube ip):30090` |
| Loki | `http://$(minikube ip):30100` |
| Grafana | `http://$(minikube ip):30301` |

Alloy работает внутри namespace, Prometheus собирает его метрики. Перед размещением нескольких сервисов в одном кластере проверь уникальность NodePort.

Удалить демонстрационное окружение:

```bash
kubectl delete namespace notifications
```

Удаление namespace также удалит PVC и демонстрационные данные.

## Что входит в шаблон

- JSON-логи содержат имя сервиса и контекст HTTP-запроса.
- Prometheus собирает количество запросов и задержки с ограниченными route labels.
- Liveness не зависит от PostgreSQL, readiness проверяет подключение к базе.
- Docker Compose запускает API, PostgreSQL и стек наблюдаемости.
- Kubernetes использует Deployment для API и StatefulSet с PVC для PostgreSQL.
- CI выполняет форматирование Go, vet, тесты с race detector против PostgreSQL и сборку Docker-образа.

Это стартовый шаблон, а не полностью управляемая production-платформа. Замени демонстрационный endpoint `records` на бизнес-логику своего сервиса.
