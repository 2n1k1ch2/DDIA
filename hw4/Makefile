.DEFAULT_GOAL := help

.PHONY: help up down clean ps logs init-logs fsck map-no-combiner map-combiner \
	datanode-stop datanode-start hdfs-read clickhouse-hourly clickhouse-top \
	clickhouse-quantiles redis-config leaderboard redis-top redis-memory

help: ## Показать доступные команды
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "%-23s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Собрать образы и запустить стенд
	docker compose up -d --build

down: ## Удалить контейнеры и сеть, сохранив данные в volumes
	docker compose down

clean: ## Удалить контейнеры, сеть и volumes со всеми данными стенда
	docker compose down -v

ps: ## Показать состояние контейнеров, включая init
	docker compose ps -a

logs: ## Следить за логами всех сервисов
	docker compose logs -f

init-logs: ## Посмотреть логи инициализации HDFS и ClickHouse
	docker compose logs -f hdfs-init clickhouse

fsck: ## Показать блоки HDFS и расположение реплик
	docker compose exec -T namenode hdfs fsck /events/events.csv -files -blocks -locations

map-no-combiner: ## Запустить MapReduce без combiner
	docker compose exec -T namenode bash /work/run.sh no-combiner

map-combiner: ## Запустить MapReduce с combiner
	docker compose exec -T namenode bash /work/run.sh combiner

datanode-stop: ## Остановить первую DataNode для эксперимента
	docker compose stop datanode1

datanode-start: ## Вернуть первую DataNode после эксперимента
	docker compose start datanode1

hdfs-read: ## Прочитать файл из HDFS без вывода его содержимого
	docker compose exec -T namenode bash -c 'hdfs dfs -cat /events/events.csv > /dev/null && echo "Файл прочитан успешно"'

clickhouse-hourly: ## Число событий по типам и часам
	docker compose exec -T clickhouse sh -c 'clickhouse-client --user analyst_ro --password analyst-homework-password < /queries/01_hourly.sql'

clickhouse-top: ## Топ-10 пользователей по покупкам
	docker compose exec -T clickhouse sh -c 'clickhouse-client --user analyst_ro --password analyst-homework-password < /queries/02_top.sql'

clickhouse-quantiles: ## Квантили суммы по странам
	docker compose exec -T clickhouse sh -c 'clickhouse-client --user analyst_ro --password analyst-homework-password < /queries/03_quantiles.sql'

redis-config: ## Показать настройки AOF и памяти Redis
	docker compose exec -T redis redis-cli CONFIG GET maxmemory maxmemory-policy appendonly

leaderboard: ## Запустить нагрузку на лидерборд
	docker compose run --rm leaderboard

redis-top: ## Показать топ-10 лидерборда
	docker compose exec -T redis redis-cli ZREVRANGE leaderboard 0 9 WITHSCORES

redis-memory: ## Показать использование памяти Redis
	docker compose exec -T redis redis-cli INFO memory
