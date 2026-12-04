# Чек-лист доказательств (сохранять в docs/screenshots)

| № / имя PNG | Что показать | Команда / источник |
|---|---|---|
| 01-environment | версии и среда | `go version; docker version; minikube version; kubectl version --client; helm version` |
| 02-source | архитектура и объем Go-кода | `find . -name '*.go' -print; find . -name '*.go' -exec wc -l {} +` |
| 03-tests | тесты, MAPE, FPR, recall и race | `go test -race -v ./...` |
| 04-image | размер образа | `docker image ls go-streaming-analytics` |
| 05-compose | работа сервисов | `docker compose ps; docker compose logs --tail=20 app` |
| 06-api | 50 событий и аномалия | `bash scripts/smoke.sh` |
| 07-local-500 | 500 RPS, 5 минут | `bash scripts/load.sh 500 5m local` |
| 08-local-1200 | фактические >=1000 RPS | `bash scripts/load.sh 1200 2m local` |
| 09-cluster | узлы кластера | `kubectl get nodes -o wide; minikube status` |
| 10-deployment | 2 реплики, Redis, Service/Ingress | `kubectl -n streaming get deploy,pods,svc,ingress -o wide` |
| 11-config | HPA, ConfigMap | `kubectl -n streaming get hpa,cm; kubectl -n streaming describe hpa stream` |
| 12-helm | установки мониторинга | `helm list -A; kubectl -n monitoring get pods` |
| 13-prom-targets | scrape всех реплик | Prometheus /targets |
| 14-grafana-overview | RPS, p95, аномалии | Grafana Streaming overview во время теста |
| 15-grafana-scaling | реплики, успешность, очередь | Grafana Streaming scaling |
| 16-hpa-live | рост реплик | `kubectl -n streaming get hpa -w` (отдельный терминал) |
| 17-cpu | использование CPU | `kubectl -n streaming top pods` во время нагрузки |
| 18-k8s-load | 500 RPS 5 мин и высокий тест | Locust CSV/HTML + терминал, Ingress |
| 19-alert | правило и firing | Prometheus /alerts и Alertmanager |
| 20-pprof | профиль CPU | `go tool pprof -top ...` |
| 21-redis | политика/память | `kubectl -n streaming exec redis-master-0 -- redis-cli CONFIG GET maxmemory-policy` (имя pod уточнить), `redis-cli INFO memory` |
| 22-cache-off | результаты GET без кэша | Locust с CACHE=0 |
| 23-cache-on | результаты GET с кэшем | Locust с CACHE=1 |
| 24-logs | логи после теста | `kubectl -n streaming logs -l app=stream --prefix --tail=30` |
| 25-github | GitHub и CI | после push |

Не снимать секреты. Скриншот — дополнение к текстовым логам/CSV. Если требование не достигнуто, сохранить фактический результат и повторить после оптимизации, не подменять цифры. Для HPA записать начальное, пиковое и конечное число реплик. Для теста 500 RPS использовать `BASE=http://<проверенный ingress> bash scripts/load.sh 500 5m k8s`; 1200 аналогично. Для cache: `.venv/bin/locust -f tests/cache_locust.py --headless -H http://localhost:8080 -u 50 -r 10 -t 60s --csv docs/results/cache-off` с префиксом `CACHE=0` и `CACHE=1` для cache-on; прогреть cache-test через smoke. Для алерта нагрузка с 1% искусственных всплесков обычно достаточна, но проверить фактически. Для pprof см. README.
