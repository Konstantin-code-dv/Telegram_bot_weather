package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Konstantin-code-dv/weatherbot/clients/openweather"
	"github.com/Konstantin-code-dv/weatherbot/handler"
	"github.com/Konstantin-code-dv/weatherbot/repository"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	//Подключение к БД
	conn, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()
	//Проверка подключения к БД
	err = conn.Ping(context.Background())
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	log.Println("Подключение к БД успешно.")

	//Создаем нового бота
	bot, err := tgbotapi.NewBotAPI(os.Getenv("BOT_TOKEN"))
	if err != nil {
		log.Panic(err)
	}
	//Включаем режим отладки - бот будет выводить подробные логи о всех запросах к API
	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	owClient := openweather.New(os.Getenv("API_KEY_WEATHER"))

	userRepo := repository.NewRepo(conn)

	botHandler := handler.NewHadler(bot, owClient, userRepo)

	botHandler.Start()

}
