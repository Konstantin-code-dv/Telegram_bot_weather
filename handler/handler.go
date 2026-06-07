package handler

import (
	"context"
	"fmt"
	"log"
	"math"

	"github.com/Konstantin-code-dv/weatherbot/clients/openweather"
	"github.com/Konstantin-code-dv/weatherbot/models"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type userRepository interface {
	//получить город пользователя
	GetUserCity(ctx context.Context, userID int64) (string, error)
	//создание пользователя
	CreatUser(ctx context.Context, userID int64) error
	//изменить город юзера
	UpdateCity(ctx context.Context, userID int64, city string) error
	//получение или создание пользователя
	GetUser(ctx context.Context, userID int64) (*models.User, error)
	//если пользователь есть
	//IsUserExist(ctx context.Context, userID int64) (bool, error) нужно реализовать чтобы не гонять GetUser
}

type Hadler struct {
	bot      *tgbotapi.BotAPI
	owClient *openweather.OpenWeatherClient
	userRepo userRepository
}

func NewHadler(bot *tgbotapi.BotAPI, owClient *openweather.OpenWeatherClient, userRepo userRepository) *Hadler {
	return &Hadler{
		bot:      bot,
		owClient: owClient,
		userRepo: userRepo,
	}
}

func (h *Hadler) Start() {
	// NewUpdate(0) - 0 означает, что мы получаем все обновления, включая пропущенные
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60 // Это максимальное время ожидания новых сообщений от сервера Telegram

	// Получаем канал (channel) обновлений - через него будут приходить все новые сообщения
	// GetUpdatesChan запускает горутину, которая постоянно опрашивает сервер Telegram
	updates := h.bot.GetUpdatesChan(u)

	for update := range updates {
		h.HandlerUpdate(update)

	}
}
func (h *Hadler) HandlerUpdate(update tgbotapi.Update) {

	if update.Message == nil {
		return
	}

	/*//Обработка слэша с помощью пакета strings
	if strings.HasPrefix(update.Message.Text, "/") {
		log.Printf("New comand [%s] %s", update.Message.From.UserName, update.Message.Text)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Такая команда не доступна")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}*/
	ctx := context.Background()

	//Но можно обработать с помощью пакета telegram bota
	if update.Message.IsCommand() {
		err := h.ensureUser(ctx, update)
		if err != nil {
			log.Println("error ensureUser", err)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка")
			msg.ReplyToMessageID = update.Message.MessageID
			h.bot.Send(msg)
			return
		}
		switch update.Message.Command() {
		case "city":
			h.handleSetCity(ctx, update)
			return
		case "weather":
			h.handleSendWeather(ctx, update)
			return

		default:
			log.Printf("New comand [%s] %s", update.Message.From.UserName, update.Message.Text)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Такая команда не доступна")
			msg.ReplyToMessageID = update.Message.MessageID
			h.bot.Send(msg)
			return

		}
	}

	/* //Этот код обрабатывает погоду просто по названию города
		log.Printf("New comand[%s] %s", update.Message.From.UserName, update.Message.Text)
		coordinate, err := h.owClient.Coordinate(update.Message.Text)
		if err != nil {
			log.Println(err)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не смогли получить координаты")
			msg.ReplyToMessageID = update.Message.MessageID
			h.bot.Send(msg)
			return

		}

		weather, err := h.owClient.Weather(coordinate.Lat, coordinate.Lon)
		if err != nil {
			log.Println(err)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не смогли получить погоду в вашем городе")
			msg.ReplyToMessageID = update.Message.MessageID
			h.bot.Send(msg)
			return

		}
		// В данном случае отвечаем тем же текстом, который прислал пользователь (эхо-бот)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Температура в %s: %d°C", update.Message.Text, int(math.Round(weather.Temp))))

		// Бот будет отвечать с цитированием исходного сообщения
		msg.ReplyToMessageID = update.Message.MessageID

		// Отправляем сообщение через Telegram API
		// bot.Send - синхронная операция, которая отправляет сообщение и ждёт ответ
		h.bot.Send(msg)

	}*/
}

// Метод получения погоды
func (h *Hadler) handleSendWeather(ctx context.Context, update tgbotapi.Update) {

	city, err := h.userRepo.GetUserCity(ctx, update.Message.From.ID)

	if err != nil {
		log.Println("Ошибка в userRepo.UpdateCity:", err)
		msgText := fmt.Sprintf("Произошла ошибка", city)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, msgText)
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}

	if city == "" {
		log.Printf("New comand [%s] %s", update.Message.From.UserName, update.Message.Text)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Сначало установите город с помощью команды /city")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}
	log.Printf("New comand[%s] %s", update.Message.From.UserName, update.Message.Text)
	coordinate, err := h.owClient.Coordinate(city)
	if err != nil {
		log.Println(err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не смогли получить координаты")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return

	}

	weather, err := h.owClient.Weather(coordinate.Lat, coordinate.Lon)
	if err != nil {
		log.Printf("Ошибка из функции owClient.Weather: %v ", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не смогли получить погоду в вашем городе")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return

	}
	// В данном случае отвечаем тем же текстом, который прислал пользователь (эхо-бот)
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Температура в %s: %d°C", city, int(math.Round(weather.Temp))))

	// Бот будет отвечать с цитированием исходного сообщения
	msg.ReplyToMessageID = update.Message.MessageID

	// Отправляем сообщение через Telegram API
	// bot.Send - синхронная операция, которая отправляет сообщение и ждёт ответ
	h.bot.Send(msg)
	return
}

// Метод получения координат города
func (h *Hadler) handleSetCity(ctx context.Context, update tgbotapi.Update) {
	city := update.Message.CommandArguments()
	err := h.userRepo.UpdateCity(ctx, update.Message.From.ID, city)
	if err != nil {
		log.Println("Ошибка в userRepo.UpdateCity:", err)
		msgText := fmt.Sprintf("Произошла ошибка", city)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, msgText)
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}
	log.Printf("New comand [%s] %s", update.Message.From.UserName, update.Message.Text)
	msgText := fmt.Sprintf("Город %s сохранён", city)
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, msgText)
	msg.ReplyToMessageID = update.Message.MessageID
	h.bot.Send(msg)
	return

}

// Повторяющийся блок кода - если приходит ошибка
func (h *Hadler) ensureUser(ctx context.Context, update tgbotapi.Update) error {
	user, err := h.userRepo.GetUser(ctx, update.Message.From.ID)
	if err != nil {
		return fmt.Errorf("error userRepo.GetUser: %w", err)
	}
	//Если такого пользователя нет в базе то создадим его
	if user == nil {
		err := h.userRepo.CreatUser(ctx, update.Message.From.ID)
		if err != nil {
			return fmt.Errorf("error userRepo.CreatUser: %w", err)
		}

	}
	return nil
}
