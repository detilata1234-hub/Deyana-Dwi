package telegram

import (
	"fmt"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"main/ai"
)

func InitBot() {

	token := os.Getenv("TELEGRAM_BOT_TOKEN")

	if token == "" {
		panic("TELEGRAM_BOT_TOKEN belum diisi di .env")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		panic(err)
	}

	fmt.Println("====================================")
	fmt.Println("Bot Telegram aktif :", bot.Self.UserName)
	fmt.Println("====================================")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {

		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID

		pesan := update.Message.Text

		fmt.Println("====================================")
		fmt.Println("PENGIRIM :", update.Message.From.UserName)
		fmt.Println("CHAT ID  :", chatID)
		fmt.Println("PESAN    :", pesan)
		fmt.Println("====================================")

		// Tanya AI
		jawaban := ai.TanyaAi(
			fmt.Sprintf("%d", chatID),
			pesan,
		)

		msg := tgbotapi.NewMessage(chatID, jawaban)

		_, err := bot.Send(msg)

		if err != nil {
			fmt.Println(err)
		}
	}
}