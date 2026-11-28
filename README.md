# DDIA — HW3: очередь Kafka

Модельный стенд состоит из трёх Kafka broker-ов, трёх producer-ов, трёх
consumer-ов одной группы и PostgreSQL sink. Producer-ы публикуют события в
`events`, poison-события отправляются в `events.dlt`.

## Команды

### Базовая работа со стендом

```bash
# Поднять весь стенд в фоне: Kafka, Postgres, producer-ы и consumer-ы.
make up

# Посмотреть состояние контейнеров.
docker compose ps

# Запустить проверку обработанных событий.
make verify

# Смотреть логи всех сервисов (Ctrl+C завершает только просмотр логов).
make logs

# Остановить и удалить контейнеры
make down
```

### Команды Make

```bash
make help    # список команд
make build   # собрать Go-бинарники локально
make test    # unit-тесты
make check   # test + go vet
make up      # docker compose up -d --build
make down    # docker compose down -v 
make logs    # docker compose logs -f
make verify  # проверить sink и events.dlt
```


