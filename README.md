# LinkTracker

**LinkTracker** – Telegram-бот, который отслеживает изменения на веб-страницах и оперативно информирует пользователя о
них.

## Инструкция по запуску бота (протестировано на Windows)

1. **Создать файл `.env` в корне проекта** со следующим содержимым:
   ```
    TELEGRAM_BOT_TOKEN=ваш_токен

    BOT_UPDATES_TIMEOUT=60
    BOT_SERVER_PORT=8081
    BOT_URL=http://bot:8081
    
    SCRAPPER_PORT=8080
    SCRAPPER_URL=http://scrapper:8080
    CHECK_INTERVAL=30
   
    HTTP_TIMEOUT=10
    RETRIES_COUNT=5
    RETRIES_DELAY=1
    RETRIES_STATUSES=500,502,503,504
    CB_NAME="Circuit breaker"
    CB_MAX_REQUESTS=10
    CB_INTERVAL=5
    CB_TIMEOUT=5
    CB_MINIMUM_REQUIRED_CALLS=5
    CB_FAILURE_RATE_THRESHOLD=0.5
    RL_FREQUENCY=10
    RL_BURST=20
    
    BATCH_SIZE=50
    WORKERS_COUNT=5
    ACCESS_TYPE=желаемый тип (SQL или ORM)
    SENDER=(kafka, http или fallback)
    
    GH_TOKEN=ваш_токен
    SO_TOKEN=ваш_токен
    
    LOG_LEVEL=info
    SHUTDOWN_TIMEOUT=5

    DB_HOST=db
    DB_PORT=5432
    DB_USER=юзер_бд
    DB_PASSWORD=пароль_бд
    DB_NAME=название_бд

    KAFKA_UI_PORT=8082
    KAFKA_BROKERS=kafka1:9092,kafka2:9093,kafka3:9094
    KAFKA_RAW_TOPIC=link.raw-updates
    KAFKA_PROCESSED_TOPIC=link.processed-updates
    
    PRODUCER_BATCH_SIZE=100
    PRODUCER_BATCH_TIMEOUT=10
    CONSUMER_MAX_RETRIES=5
    CONSUMER_RETRY_INTERVAL=3
    CONSUMER_GROUP=bot-group
    KAFKA_DLQ_TOPIC=link-updates-dlq
   
    CACHE_ADDRS=valkey-node-0:6379,valkey-node-1:6379,valkey-node-2:6379
    CACHE_TTL=300
    CSC=true
    CSC_TTL=60
   
    AI_PORT=8082
    AI_URL=http://ai:8082
    AI_TOKEN=ваш_токен_для_Hugging_Face_Inference_API
   ```

2. **Запустить docker контейнеры** – в корне проекта выполнить команду:
   ```bash
   docker compose up --build -d
   ```



Ура, бот запущен!


## Тестирование

Для запуска всех тестов выполните команду:

   ```bash
       make test
   ```

По умолчанию тесты используют те же переменные окружения, что и основной бот (см. файл .env).

### Результаты нагрузочных тестов
**1. Без кэширования**

![img.png](images/img.png)

**2. С кэшированием в Valkey**

![img_1.png](images/img_1.png)

**3. С client side caching**

![img_2.png](images/img_2.png)