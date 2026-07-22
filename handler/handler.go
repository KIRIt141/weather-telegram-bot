package handler

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/KIRIt141/weatherbot/clients/openweather"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	bot      *tgbotapi.BotAPI
	owClient *openweather.OpenweatherClient
}

func New(bot *tgbotapi.BotAPI, owClient *openweather.OpenweatherClient) *Handler {
	return &Handler{
		bot:      bot,
		owClient: owClient,
	}
}

func (h *Handler) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := h.bot.GetUpdatesChan(u)

	for update := range updates {
		h.HandleUpdate(update)
	}
}

func (h *Handler) HandleUpdate(upgrate tgbotapi.Update) {

	if upgrate.Message != nil {
		log.Printf("[%s] %s", upgrate.Message.From.UserName, upgrate.Message.Text)

		userText := upgrate.Message.Text
		command := strings.ToLower(strings.TrimSpace(userText))

		if command == "/start" {
			msg := tgbotapi.NewMessage(
				upgrate.Message.Chat.ID, "Привет! Я погодный бот, напиши мне название города!")
			msg.ReplyToMessageID = upgrate.Message.MessageID
			h.bot.Send(msg)
			return
		}
	}

	coordinates, err := h.owClient.Coordinates(upgrate.Message.Text)
	if err != nil {
		msg := tgbotapi.NewMessage(upgrate.Message.Chat.ID, "Не смогли получить координаты")
		msg.ReplyToMessageID = upgrate.Message.MessageID
		h.bot.Send(msg)
		return
	}

	weather, err := h.owClient.Weather(coordinates.Lat, coordinates.Lon)
	if err != nil {
		msg := tgbotapi.NewMessage(upgrate.Message.Chat.ID, "Не смогли получить погоду в этой местности")
		msg.ReplyToMessageID = upgrate.Message.MessageID
		h.bot.Send(msg)
		return
	}

	msg := tgbotapi.NewMessage(
		upgrate.Message.Chat.ID,
		fmt.Sprintf("Температура в %s: %d°C", upgrate.Message.Text, int(math.Round(weather.Temp))),
	)
	msg.ReplyToMessageID = upgrate.Message.MessageID

	h.bot.Send(msg)
}
