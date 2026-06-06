# Observability & Monitoring

## Инструкция по запуску инфраструктуры мониторинга

Мониторинг реализован по **Push-модели** (бонус). Сервисы самостоятельно отправляют метрики в Prometheus Pushgateway, откуда их забирает Prometheus.

1. Поднимите инфраструктуру проекта через Docker Compose
2. Откройте Grafana в браузере по адресу: http://localhost:3000 (логин/пароль по умолчанию: admin / admin).
3. Перейдите в раздел Connections -> Data sources, добавьте Prometheus и укажите URL: http://prometheus:9090 (нажмите Save & test).
4. Импортируйте готовый дашборд: перейдите в Dashboards -> New -> Import, загрузите файл observability.json из репозитория.


## Подключенные метрики

Были добавлены все метрики из условия:
![img_3.png](images/img_3.png)
![img_4.png](images/img_4.png)


## PromQL запросы, используемые в дашборде

1. RAM

    Отображает потребление памяти приложением.

    ![img_5.png](images/img_5.png)

2. RED Rate 

    Rate (Количество запросов в секунду)

    ![img_6.png](images/img_6.png)

3. RED Errors

   Errors (Количество ошибок 5хх и 4хх в секунду)

    ![img_7.png](images/img_7.png)

4. RED Duration

   Duration (Среднее время ответа эндпоинтов API)

    ![img_8.png](images/img_8.png)

5. Messages per second

    Количество пользовательских команд в секунду

    ![img_9.png](images/img_9.png)

6. Active Links

    Количество активных ссылок в БД

    ![img_10.png](images/img_10.png)

7. Request counter

    Общее количество запросов к боту

    ![img_11.png](images/img_11.png)

8. Sent notifications

    Количество отправленных нотификаций

    ![img_12.png](images/img_12.png)

9. Request duration percentiles

    Перцентили времени работы скраппера (50, 95, 99) по внешним источникам

    ![img_13.png](images/img_13.png)

10. Command duration percentile

    Перцентили времени обработки команд бота (50, 95, 99)

    ![img_14.png](images/img_14.png)


## Бонусы

1. Отправка метрик по Push-модели (Prometheus Pushgateway).
2. Настроен Alerting на метрику потребления RAM (High RAM usage > 500MB) с отправкой уведомлений в Telegram через Contact Point.

    ![img_15.png](images/img_15.png)

    ![img_16.png](images/img_16.png)  ![img_17.png](images/img_17.png)
