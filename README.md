# Go Streaming Analytics

Учебный сервис обработки CPU/RPS. Go 1.22+, Redis, Prometheus, Kubernetes, Grafana, Locust. Статистика по каждому device_id: среднее по 50 событиям, прогноз следующего события по предшествующему окну, двусторонний z-score > 2σ (|z| > 2). Первые 50 событий — прогрев; при нулевой дисперсии изменение помечается аномалией, конечное значение z ограничено MaxFloat64. Redis хранит 51 событие для пересчёта последнего результата и отдельный кэш результата, TTL 1 час. Go workers + bounded channel; Redis Lua CAS атомарно фиксирует рассчитанное в Go состояние, не вычисляет статистику. Порядок — порядок успешных записей, не timestamp. Нет гарантий exactly-once при повторе запроса. При перегрузке 503/504. Redis — единая точка отказа учебной среды; без персистентности и авторизации, не для публичного доступа. Политика noeviction сохраняет согласованность истории и кэша до TTL; при нехватке памяти запросы могут завершаться ошибками.

## Быстрый старт на Mac

```bash
go mod tidy
go test -race -v ./... | tee docs/results/go-test.log
go vet ./...
docker build -t go-streaming-analytics:local .
docker compose up -d --build
docker compose ps
bash scripts/smoke.sh | tee docs/results/smoke-local.log
python3 -m venv .venv
.venv/bin/pip install -r tests/requirements.txt
bash scripts/load.sh 500 5m local
bash scripts/load.sh 1200 2m local
```

1200 — предлагаемая нагрузка, не измеренный RPS. Успех определяется фактическим successful RPS и p95, не числом пользователей. Locust constant_throughput задаёт верхний целевой темп на пользователя, не гарантирует его. Учитывать ramp-up и фактические CSV. Для сравнения кэша запустить smoke, затем CACHE=0 и CACHE=1 с одинаковыми пользователями и длительностью (чередовать порядок, повторить трижды), сравнить p95/mean; GET benchmark, не ускорение POST. Доказательство снижения 20% только при измеренном результате.

## Kubernetes

`docker compose down` перед port-forward. `bash scripts/setup-k8s.sh` (потребуется Docker Desktop с достаточной памятью). При ошибке Bitnami image pull — сначала удалить Helm release `helm uninstall redis -n streaming`, затем `kubectl apply -f k8s/redis-fallback.yaml` и продолжить оставшиеся команды скрипта вручную. Не применять обе реализации одновременно. Helm версии записать через `helm list -A`; доступность образов и chart-схемы проверить на Mac. Ingress тестировать через `minikube tunnel` в отдельном терминале и фактически назначенный адрес; port-forward одного pod не годится для проверки HPA. Для балансировки нагрузки можно использовать `kubectl -n streaming port-forward svc/stream 8080:8080` для smoke, но для HPA использовать Ingress. На Mac с Docker driver туннель может потребовать отдельной настройки.

Grafana: `kubectl -n monitoring port-forward svc/grafana 3000:80`; пароль: `kubectl -n monitoring get secret grafana -o jsonpath='{.data.admin-password}' | base64 -D` (не фотографировать пароль). Импортировать оба JSON из monitoring. Prometheus: `kubectl -n monitoring port-forward svc/prometheus-server 9090:80`. Alertmanager: `kubectl -n monitoring port-forward svc/prometheus-alertmanager 9093:9093`. Alert rule проверяется в Prometheus Rules/Alerts и Alertmanager; внешние уведомления не настроены.

Для pprof локально: запустить Redis отдельно (например `docker run --rm -p 127.0.0.1:6379:6379 redis:7-alpine`), затем `ENABLE_PPROF=true go run ./cmd/server`; `go tool pprof -top 'http://127.0.0.1:6060/debug/pprof/profile?seconds=30'` во время нагрузки. Не открывать debug порт наружу.

## Метрики и критерии

- `sum(rate(stream_http_requests_total{route="ingest",status="success"}[1m]))` — успешные RPS.
- p95: `histogram_quantile(0.95,sum by(le)(rate(stream_http_duration_seconds_bucket{route="ingest"}[1m])))`.
- `sum(increase(stream_anomalies_total[1m]))` — аномалии в минуту; доля аномалий `sum(rate(stream_anomalies_total[1m])) / sum(rate(stream_events_total[1m]))`.
- `kubectl get hpa -n streaming -w`, `kubectl top pods -n streaming`. 4 pod — проверяемая цель, не гарантия; HPA зависит от CPU requests, длительности и балансировки.
- Синтетическая точность = 100 − MAPE (ненулевые значения), FPR = FP/(FP+TN), recall = TP/(TP+FN). Набор детерминированный, не доказательство качества на реальных данных.
- Успешность HTTP ≥99% — прокси стабильности теста, не SLA доступности. Записать длительность и ошибки.

См. `docs/evidence-checklist.md`. PDF и презентация создаются после получения реальных артефактов. До запуска `go mod tidy` файл go.sum отсутствует: внешние зависимости недоступны в среде подготовки архива. Полная сборка и интеграция пока не подтверждены.
