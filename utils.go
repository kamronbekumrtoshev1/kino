package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// State management
var userStates = make(map[int64]string)
var userTempData = make(map[int64]string)

func GetText(userID int64, key string, params ...map[string]interface{}) string {
	lang := GetUserLanguage(userID)
	text, exists := TEXTS[lang][key]
	if !exists {
		text = TEXTS["uz"][key]
	}

	if len(params) > 0 {
		return FormatText(text, params[0])
	}
	return text
}

func IsSubscribed(bot *tgbotapi.BotAPI, userID int64) bool {
	if userID == ADMIN_ID {
		return true
	}

	for _, channel := range CHANNELS {
		chatConfig := tgbotapi.ChatInfoConfig{
			ChatConfig: tgbotapi.ChatConfig{
				SuperGroupUsername: channel,
			},
		}

		chat, err := bot.GetChat(chatConfig)
		if err != nil {
			log.Printf("Error getting chat %s: %v", channel, err)
			return false
		}

		memberConfig := tgbotapi.GetChatMemberConfig{
			ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
				ChatID: chat.ID,
				UserID: userID,
			},
		}

		member, err := bot.GetChatMember(memberConfig)
		if err != nil {
			log.Printf("Error checking subscription for channel %s: %v", channel, err)
			return false
		}

		if member.Status == "left" || member.Status == "kicked" {
			return false
		}
	}
	return true
}

func MainMenu(userID int64) tgbotapi.ReplyKeyboardMarkup {
	var rows [][]tgbotapi.KeyboardButton

	row1 := tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton(GetText(userID, "random_movie")),
		tgbotapi.NewKeyboardButton(GetText(userID, "watch_later")),
	)
	row2 := tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton(GetText(userID, "statistics")),
		tgbotapi.NewKeyboardButton(GetText(userID, "help")),
	)

	rows = append(rows, row1, row2)

	if userID == ADMIN_ID {
		row3 := tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(GetText(userID, "admin_panel")),
		)
		rows = append(rows, row3)
	}

	return tgbotapi.NewReplyKeyboard(rows...)
}

func PhoneRequestMenu(userID int64) tgbotapi.ReplyKeyboardMarkup {
	button := tgbotapi.NewKeyboardButton(GetText(userID, "send_phone"))
	button.RequestContact = true

	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(button),
	)
}

func AdminPanelMenu() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("➕ Kino qo'shish"),
			tgbotapi.NewKeyboardButton("🗑 Kino o'chirish"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🎬 Kinolar ro'yxati"),
			tgbotapi.NewKeyboardButton("📢 Reklama yuborish"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🚫 Bloklash"),
			tgbotapi.NewKeyboardButton("🔓 Blokdan ochish"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("👥 Foydalanuvchilar ro'yxati"),
			tgbotapi.NewKeyboardButton("🔍 Foydalanuvchini qidirish"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📊 Batafsil Statistika"),
			tgbotapi.NewKeyboardButton("🔙 Ortga"),
		),
	)
}

func LanguageKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇺🇿 O'zbek", "lang_uz"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇷🇺 Русский", "lang_ru"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇬🇧 English", "lang_en"),
		),
	)
}

func SubscriptionKeyboard(userID int64) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	for _, channel := range CHANNELS {
		channelName := strings.TrimPrefix(channel, "@")
		button := tgbotapi.NewInlineKeyboardButtonURL(
			GetText(userID, "subscribe_button"),
			fmt.Sprintf("https://t.me/%s", channelName),
		)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(button))
	}

	checkButton := tgbotapi.NewInlineKeyboardButtonData(
		GetText(userID, "check_button"),
		"check_sub_final",
	)
	rows = append(rows, tgbotapi.NewInlineKeyboardRow(checkButton))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func MovieKeyboard(userID int64, movieURL string, movieID int) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL(GetText(userID, "watch_button"), movieURL),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				GetText(userID, "watch_later_button"),
				fmt.Sprintf("fav_%d", movieID),
			),
		),
	)
}

func FavoritesKeyboard(userID int64, favorites []struct {
	MovieID int
	Title   string
	Year    int
}) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	for _, fav := range favorites {
		button := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("🎬 %s", fav.Title),
			fmt.Sprintf("get_%d", fav.MovieID),
		)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(button))
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func IsNumeric(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func SetUserState(userID int64, state string) {
	userStates[userID] = state
}

func GetUserState(userID int64) string {
	return userStates[userID]
}

func ClearUserState(userID int64) {
	delete(userStates, userID)
	delete(userTempData, userID)
}

func SetTempData(userID int64, data string) {
	userTempData[userID] = data
}

func GetTempData(userID int64) string {
	return userTempData[userID]
}

// Admin states
const (
	StateNone                 = ""
	StateWaitingMovieData     = "waiting_movie_data"
	StateWaitingAdText        = "waiting_ad_text"
	StateWaitingBanID         = "waiting_ban_id"
	StateWaitingUnbanID       = "waiting_unban_id"
	StateWaitingSearchID      = "waiting_search_id"
	StateWaitingDeleteMovieID = "waiting_delete_movie_id"
)
