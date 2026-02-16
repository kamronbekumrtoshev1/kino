package main

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	// Initialize database
	InitDB()
	defer CloseDB()

	// Create bot
	bot, err := tgbotapi.NewBotAPI(TOKEN)
	if err != nil {
		log.Fatal("Error creating bot:", err)
	}

	bot.Debug = false
	log.Printf("✅ Bot authorized on account: %s", bot.Self.UserName)

	// Configure updates
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	log.Println("🚀 Bot started successfully! Listening for updates...")

	// Handle updates
	for update := range updates {
		// Handle callback queries
		if update.CallbackQuery != nil {
			go HandleCallbackQuery(bot, update.CallbackQuery)
			continue
		}

		// Handle messages
		if update.Message != nil {
			// Check if user is banned (middleware)
			user, err := GetUser(update.Message.From.ID)
			if err == nil && user.IsBanned == 1 {
				lang := GetUserLanguage(update.Message.From.ID)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, TEXTS[lang]["banned"])
				bot.Send(msg)
				continue
			}

			// Handle /start command
			if update.Message.IsCommand() && update.Message.Command() == "start" {
				go HandleStart(bot, update.Message)
				continue
			}

			// Handle contact (phone number)
			if update.Message.Contact != nil {
				go HandleContact(bot, update.Message)
				continue
			}

			// Handle text messages
			if update.Message.Text != "" {
				go HandleTextMessage(bot, update.Message)
				continue
			}
		}
	}
}
