package main

import (
	"log"
	"os"

	"github.com/KIRIt141/weatherbot/clients/openweather"
	"github.com/KIRIt141/weatherbot/handler"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Предупреждение: Файл .env не найден, читаем переменные окружения ОС")
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("BOT_TOKEN"))
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	owCliet := openweather.New(os.Getenv("OPENWEATHERAPIKEY"))

	botHandler := handler.New(bot, owCliet)

	botHandler.Start()
}
