# Практика 10. Метрики и структурированные логи

В каждом из восьми сервисов HTTP-обработчик измеряет длительность запроса и его статус. Запросы к /health и /metrics исключены из подсчёта пользовательского трафика. По одному обработчику на каждый язык обслуживает все сервисы соответствующего стека.

## Демонстрация

Из корня проекта запустите один из вариантов. Docker Compose:

```bash
docker compose -f compose.yaml -f compose.observability.yaml up -d --build
```

Podman на macOS (из терминала, где запущена Podman Machine):

```bash
engine_socket=$(podman info --format '{{.Host.RemoteSocket.Path}}')
export CONTAINER_LOG_SOCKET="${engine_socket#unix://}"
podman-compose -f compose.yaml -f compose.observability.yaml up -d --build
```

При нестандартном имени проекта задайте `COMPOSE_PROJECT_NAME` перед запуском. По этой метке Alloy выбирает контейнеры проекта. Для контрольного HTTP-запроса выполните:

```bash
curl -i http://127.0.0.1:8002/practice-missing
curl -s http://127.0.0.1:8002/metrics
```

Вызов неизвестного пути даёт 404. При повторном запросе к /metrics счётчик с status_class="4xx" увеличивается на единицу.

Откройте Prometheus на http://127.0.0.1:9090/targets. Все восемь целей должны быть UP. Откройте Grafana на http://127.0.0.1:3300/d/billiards-http (порт переопределяется GRAFANA_PORT). При первом локальном входе используются admin/admin, затем Grafana предлагает задать пароль. Источники Prometheus и Loki, дашборды метрик и журналов загружаются автоматически.

## Где посмотреть логи

Откройте [дашборд «Бильярд · Журналы»](http://127.0.0.1:3300/d/billiards-logs). Поток каждой службы получает метки `project` и `service`. Alloy читает stdout/stderr через закрытый прокси API контейнеров и отправляет их в Loki. История хранится в томе `loki-data` с периодом хранения 72 часа. В источники входят восемь приложений, PostgreSQL и RabbitMQ.

1. Запустите интеграционный тест неверной суммы. Для Podman предварительно задайте `export TEST_COMPOSE=podman-compose`.

   ```bash
   RUN_HTTP_INTEGRATION=1 python -m pytest -v tests/integration/students/test_anvar.py::test_invalid_amount_keeps_payment_pending
   ```

2. На верхней панели появятся предупреждение `payment_result_rejected` и запись `http_request` со статусом 409. Скопируйте `request_id` из записи в поле «ID запроса». Обе строки относятся к одному обращению. В предупреждении сравните `expected_amount` и `received_amount` в копейках. HTTP-ответ Go-сервиса также содержит этот идентификатор в заголовке `X-Request-ID`.
3. Для произвольного поиска откройте **Explore → Loki**. Выберите интервал, включающий запуск теста. Примеры запросов LogQL:

   ```logql
   {service="payments"} | json | event="payment_result_rejected"
   {service="payments"} | json | status="409"
   {service=~"postgres|rabbitmq"}
   ```

## Как читать результаты

- **Rate** — прирост счётчика запросов за секунду, сгруппированный по сервису.
- **Errors** — доля серверных ответов 5xx в общем трафике. Контролируемый конфликт 409 и тестовый 404 попадают в отдельный класс 4xx.
- **Duration** — отношение прироста суммарного времени обработки к приросту числа запросов за минуту. Результат — средняя длительность в секундах. Когда запросов нет, среднее не определено.
- **Лог** — JSON-событие одного HTTP-запроса в stdout. По service, method, status и duration_ms можно найти конкретные ошибки в журнале контейнера. В JSON-события не включаются тела запросов и токены.
- **Трассировка** связывает шаги межсервисного запроса общим trace ID. В рамках задания реализованы два выбранных направления — метрики и журналы.

Остановка этого стенда с сохранением томов:

```bash
docker compose -f compose.yaml -f compose.observability.yaml down
```
