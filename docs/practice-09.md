# Практика 9. CI/CD

Workflow находится в `.github/workflows/microservices.yml`. Push в main и pull request запускают три задания параллельно. Python использует pytest, Node.js запускает node:test для общей библиотеки и двух сервисов, Go выполняет go test с детектором гонок. После трёх успешных заданий Docker Compose собирает восемь образов и запускает стенд с PostgreSQL и RabbitMQ.

Интеграционное задание проверяет HTTP-контракты, события и данные PostgreSQL. Отдельно тест сохраняет контрольные объекты, Compose пересоздаёт контейнеры с прежними томами, затем pytest читает те же записи. Ошибка любого обязательного шага блокирует доставку.

## Доставка прошедшего проверку образа

В GitHub Actions выберите **Microservice tests → Run workflow → main**. Параметр `delivery` принимает `tests-only`, `dockerhub`, `yandex` или `both`. При выборе доставки CI сохраняет проверенные образы в артефакт на сутки. Тег каждого образа совпадает с полным SHA коммита.

- **Docker Hub.** Для аккаунта weirdflexer нужен репозиторий `weirdflexer/billiards-users` и секрет GitHub Actions `DOCKERHUB_TOKEN` с правом записи. Job dockerhub публикует users. Результат проверяется через `docker pull weirdflexer/billiards-users:<SHA>`.
- **Yandex Cloud.** Job yandex работает в GitHub Environment `ifvvap-prod`. ID согласованного prod-каталога задаётся переменной YC_FOLDER_ID в окружении. Образ catalog отправляется в Container Registry, затем создаётся ревизия Serverless Container `billiards-catalog`. Приложение слушает порт из переменной PORT платформы.
- **Настройки окружения.** В `ifvvap-prod` нужны секрет `YC_SA_JSON` (ключ выделенного сервисного аккаунта) и переменные `YC_FOLDER_ID`, `YC_REGISTRY_ID`, `YC_RUNTIME_SA_ID`, `YC_NETWORK_ID`, `YC_LOCKBOX_ID`. Сервисный аккаунт доставки должен иметь право пушить образ и создавать ревизию. Аккаунт исполнения должен иметь доступ к образу и используемому секрету Lockbox. Список прав зависит от сети, ключа шифрования и способа обращения к секрету, см. [описание действия](https://github.com/yc-actions/yc-sls-container-deploy).
- **Данные сервиса.** В Lockbox нужны ключи DATABASE_URL (SQLAlchemy, драйвер postgresql+psycopg) и RABBITMQ_URL. Используйте адреса PostgreSQL и RabbitMQ, доступные из выбранной prod-сети, с отдельной базой и учётными данными практики. Имена хостов postgres и rabbitmq имеют смысл только внутри Compose. Для закрытой ревизии запросы выполняются с IAM-токеном пользователя с правом вызова. Проверка готовности — GET /health с broker_connected=true, затем GET /api/tables.

Локальные unit-, компонентные и интеграционные тесты проверяют приложение. Подтверждения внешней доставки — успешный job, образ с SHA в Docker Hub и рабочая ревизия в заданном каталоге.
