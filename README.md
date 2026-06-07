# Запуск докер контейнера с postgres
docker run -p 5433:5432 --name weather-bot -e POSTGRES_PASSWORD=postgres postgres

# Запуск докер контейнера с postgres с volume
docker run -p 5433:5432 --name weather-bot -e POSTGRES_PASSWORD=postgres -v weather_bot_data:/var/lib/postgresql postgres

# Удаление всех контейнеров сразу
docker rm $(docker ps -a -q)

# Подключение к БД и работа с самой БД
docker exec -it здесь название нашего докер контейнера psql -U postgres

# Остановить контейнер (если он запущен)
docker stop weather-bot

# Удалить контейнер
docker rm weather-bot

# Или удаляем все остановленные контейнеры сразу
docker container prune -f

# Создание миграции с помощью goose
goose create init sql

# Создание новой версии
goose create add_username_column sql 

# Запуск docker compose в детач режиме
docker compose up -d

# Остановка docker compose 
docker compose down

# ⚠️ Данные будут потеряны!
docker compose down -v

# Все логи
docker compose logs

# Следить за логами в реальном времени (как при обычном up)
docker compose logs -f

# Логи конкретного сервиса
docker compose logs weather-bot

# Последние 50 строк
docker compose logs --tail=50