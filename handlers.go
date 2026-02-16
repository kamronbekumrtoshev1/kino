package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func HandleStart(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	userID := message.From.ID
	user, err := GetUser(userID)

	// Agar foydalanuvchi yangi bo'lsa yoki til tanlamagan bo'lsa
	if err != nil || user.Language == "" {
		username := ""
		if message.From.UserName != "" {
			username = message.From.UserName
		}
		fullName := message.From.FirstName
		if message.From.LastName != "" {
			fullName += " " + message.From.LastName
		}

		AddOrUpdateUser(userID, username, fullName)

		msg := tgbotapi.NewMessage(
			message.Chat.ID,
			"👋 Xush kelibsiz! / Добро пожаловать! / Welcome!\n\nTilni tanlang / Выберите язык / Choose language:",
		)
		msg.ReplyMarkup = LanguageKeyboard()
		bot.Send(msg)
		return
	}

	// Obuna tekshirish
	if !IsSubscribed(bot, userID) {
		msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "subscribe_channels"))
		msg.ReplyMarkup = SubscriptionKeyboard(userID)
		bot.Send(msg)
		return
	}

	// Telefon raqam tekshirish
	if user.PhoneNumber == "" {
		msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "phone_request"))
		msg.ReplyMarkup = PhoneRequestMenu(userID)
		bot.Send(msg)
		return
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "send_code"))
	msg.ReplyMarkup = MainMenu(userID)
	bot.Send(msg)
}

func HandleCallbackQuery(bot *tgbotapi.BotAPI, callback *tgbotapi.CallbackQuery) {
	userID := callback.From.ID
	data := callback.Data

	// Language selection
	if strings.HasPrefix(data, "lang_") {
		lang := strings.TrimPrefix(data, "lang_")
		SetUserLanguage(userID, lang)

		edit := tgbotapi.NewEditMessageText(
			callback.Message.Chat.ID,
			callback.Message.MessageID,
			TEXTS[lang]["language_selected"],
		)
		bot.Send(edit)

		time.Sleep(1 * time.Second)

		// Check subscription
		if !IsSubscribed(bot, userID) {
			msg := tgbotapi.NewMessage(callback.Message.Chat.ID, GetText(userID, "subscribe_channels"))
			msg.ReplyMarkup = SubscriptionKeyboard(userID)
			bot.Send(msg)
		} else {
			user, _ := GetUser(userID)
			if user.PhoneNumber == "" {
				msg := tgbotapi.NewMessage(callback.Message.Chat.ID, GetText(userID, "phone_request"))
				msg.ReplyMarkup = PhoneRequestMenu(userID)
				bot.Send(msg)
			} else {
				msg := tgbotapi.NewMessage(callback.Message.Chat.ID, GetText(userID, "send_code"))
				msg.ReplyMarkup = MainMenu(userID)
				bot.Send(msg)
			}
		}
		bot.Request(tgbotapi.NewCallback(callback.ID, ""))
		return
	}

	// Check subscription
	if data == "check_sub_final" {
		if IsSubscribed(bot, userID) {
			username := ""
			if callback.From.UserName != "" {
				username = callback.From.UserName
			}
			fullName := callback.From.FirstName
			if callback.From.LastName != "" {
				fullName += " " + callback.From.LastName
			}

			AddOrUpdateUser(userID, username, fullName)
			user, _ := GetUser(userID)

			deleteMsg := tgbotapi.NewDeleteMessage(callback.Message.Chat.ID, callback.Message.MessageID)
			bot.Send(deleteMsg)

			if user.PhoneNumber == "" {
				text := GetText(userID, "subscription_confirmed") + "\n" + GetText(userID, "phone_request")
				msg := tgbotapi.NewMessage(callback.Message.Chat.ID, text)
				msg.ReplyMarkup = PhoneRequestMenu(userID)
				bot.Send(msg)
			} else {
				msg := tgbotapi.NewMessage(callback.Message.Chat.ID, GetText(userID, "send_code"))
				msg.ReplyMarkup = MainMenu(userID)
				bot.Send(msg)
			}
		} else {
			alert := tgbotapi.NewCallback(callback.ID, GetText(userID, "not_subscribed"))
			alert.ShowAlert = true
			bot.Request(alert)
		}
		return
	}

	// Add to favorites
	if strings.HasPrefix(data, "fav_") {
		movieIDStr := strings.TrimPrefix(data, "fav_")
		movieID, _ := strconv.Atoi(movieIDStr)

		if AddToFavorites(userID, movieID) {
			alert := tgbotapi.NewCallback(callback.ID, GetText(userID, "added_to_favorites"))
			alert.ShowAlert = true
			bot.Request(alert)
		} else {
			alert := tgbotapi.NewCallback(callback.ID, GetText(userID, "already_in_favorites"))
			alert.ShowAlert = true
			bot.Request(alert)
		}
		return
	}

	// Get movie from favorites
	if strings.HasPrefix(data, "get_") {
		movieIDStr := strings.TrimPrefix(data, "get_")
		movieID, _ := strconv.Atoi(movieIDStr)

		movie, err := GetMovie(movieID)
		if err == nil {
			text := fmt.Sprintf("🎬 **Kino:** %s (%d)\n🆔 Kodi: `%d`", movie.Title, movie.Year, movie.MovieID)
			msg := tgbotapi.NewMessage(callback.Message.Chat.ID, text)
			msg.ParseMode = "Markdown"

			keyboard := tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonURL(GetText(userID, "watch_button"), movie.URL),
				),
			)
			msg.ReplyMarkup = keyboard
			bot.Send(msg)
			bot.Request(tgbotapi.NewCallback(callback.ID, ""))
		} else {
			alert := tgbotapi.NewCallback(callback.ID, GetText(userID, "movie_not_found"))
			alert.ShowAlert = true
			bot.Request(alert)
		}
		return
	}

	bot.Request(tgbotapi.NewCallback(callback.ID, ""))
}

func HandleContact(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	userID := message.From.ID

	if message.Contact.UserID != userID {
		msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "wrong_phone"))
		bot.Send(msg)
		return
	}

	SavePhone(userID, message.Contact.PhoneNumber)

	msg1 := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "phone_confirmed"))
	msg1.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	bot.Send(msg1)

	msg2 := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "can_use_bot"))
	msg2.ReplyMarkup = MainMenu(userID)
	bot.Send(msg2)
}

func HandleTextMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	userID := message.From.ID
	text := message.Text

	// Check if user is banned
	user, err := GetUser(userID)
	if err == nil && user.IsBanned == 1 {
		msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "banned"))
		bot.Send(msg)
		return
	}

	// Check user state for admin operations
	state := GetUserState(userID)

	// Admin panel handlers
	if userID == ADMIN_ID {
		if text == "⚙️ Admin Panel" {
			msg := tgbotapi.NewMessage(message.Chat.ID, "🛠 Admin boshqaruv paneliga xush kelibsiz:")
			msg.ReplyMarkup = AdminPanelMenu()
			bot.Send(msg)
			return
		}

		if text == "🔙 Ortga" {
			ClearUserState(userID)
			msg := tgbotapi.NewMessage(message.Chat.ID, "Asosiy menyuga qaytdingiz.")
			msg.ReplyMarkup = MainMenu(userID)
			bot.Send(msg)
			return
		}

		if text == "➕ Kino qo'shish" {
			SetUserState(userID, StateWaitingMovieData)
			msg := tgbotapi.NewMessage(message.Chat.ID, "Kino ma'lumotlarini quyidagi formatda yuboring:\n\n`Kod | Nomi | Yili | Link`")
			msg.ParseMode = "Markdown"
			bot.Send(msg)
			return
		}

		if text == "🗑 Kino o'chirish" {
			SetUserState(userID, StateWaitingDeleteMovieID)
			msg := tgbotapi.NewMessage(message.Chat.ID, "O'chirmoqchi bo'lgan kino kodini (ID) yuboring:")
			bot.Send(msg)
			return
		}

		if text == "🚫 Bloklash" {
			SetUserState(userID, StateWaitingBanID)
			msg := tgbotapi.NewMessage(message.Chat.ID, "Bloklamoqchi bo'lgan foydalanuvchi ID raqamini yuboring:")
			bot.Send(msg)
			return
		}

		if text == "🔓 Blokdan ochish" {
			SetUserState(userID, StateWaitingUnbanID)
			msg := tgbotapi.NewMessage(message.Chat.ID, "Blokdan ochmoqchi bo'lgan foydalanuvchi ID raqamini yuboring:")
			bot.Send(msg)
			return
		}

		if text == "🔍 Foydalanuvchini qidirish" {
			SetUserState(userID, StateWaitingSearchID)
			msg := tgbotapi.NewMessage(message.Chat.ID, "Foydalanuvchi ID raqamini yuboring:")
			bot.Send(msg)
			return
		}

		if text == "📢 Reklama yuborish" {
			SetUserState(userID, StateWaitingAdText)
			msg := tgbotapi.NewMessage(message.Chat.ID, "Reklama xabarini yuboring:")
			bot.Send(msg)
			return
		}

		if text == "👥 Foydalanuvchilar ro'yxati" {
			HandleUsersList(bot, message)
			return
		}

		if text == "🎬 Kinolar ro'yxati" {
			HandleMoviesList(bot, message)
			return
		}

		if text == "📊 Batafsil Statistika" {
			HandleDetailedStats(bot, message)
			return
		}

		// Handle admin states
		if state != StateNone {
			HandleAdminState(bot, message, state)
			return
		}
	}

	// Regular user handlers
	if text == GetText(userID, "random_movie") || text == "🎬 Tasodifiy film" ||
		text == "🎬 Случайный фильм" || text == "🎬 Random movie" {
		if !IsSubscribed(bot, userID) {
			return
		}

		movie, err := GetRandomMovie()
		if err == nil {
			params := map[string]interface{}{
				"title": movie.Title,
				"year":  movie.Year,
				"code":  movie.MovieID,
			}
			msgText := GetText(userID, "random_movie_result", params)
			msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
			msg.ParseMode = "Markdown"
			msg.ReplyMarkup = MovieKeyboard(userID, movie.URL, movie.MovieID)
			bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "no_movies"))
			bot.Send(msg)
		}
		return
	}

	if text == GetText(userID, "watch_later") || text == "⏰ Keyinroq ko'raman" ||
		text == "⏰ Посмотрю позже" || text == "⏰ Watch later" {
		if !IsSubscribed(bot, userID) {
			return
		}

		favorites := GetFavorites(userID)
		if len(favorites) == 0 {
			msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "no_favorites"))
			bot.Send(msg)
			return
		}

		msgText := GetText(userID, "favorites_list")
		for _, fav := range favorites {
			msgText += fmt.Sprintf("🔹 %s (%d) - Kod: `%d`\n", fav.Title, fav.Year, fav.MovieID)
		}

		msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
		msg.ParseMode = "Markdown"
		msg.ReplyMarkup = FavoritesKeyboard(userID, favorites)
		bot.Send(msg)
		return
	}

	if text == GetText(userID, "statistics") || text == "📊 Statistika" ||
		text == "📊 Статистика" || text == "📊 Statistics" {
		totalUsers, totalMovies, _, _ := GetFullStats()
		params := map[string]interface{}{
			"users":  totalUsers,
			"movies": totalMovies,
		}
		msgText := GetText(userID, "stats_text", params)
		msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	if text == GetText(userID, "help") || text == "❓ Yordam" ||
		text == "❓ Помощь" || text == "❓ Help" {
		msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "help_text"))
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	// Movie code search
	if IsNumeric(text) {
		if !IsSubscribed(bot, userID) {
			return
		}

		user, _ := GetUser(userID)
		if user.PhoneNumber == "" {
			msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "phone_request"))
			msg.ReplyMarkup = PhoneRequestMenu(userID)
			bot.Send(msg)
			return
		}

		movieID, _ := strconv.Atoi(text)
		movie, err := GetMovie(movieID)
		if err == nil {
			params := map[string]interface{}{
				"title": movie.Title,
				"year":  movie.Year,
			}
			msgText := GetText(userID, "movie_found", params)
			msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
			msg.ParseMode = "Markdown"
			msg.ReplyMarkup = MovieKeyboard(userID, movie.URL, movie.MovieID)
			bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, GetText(userID, "movie_not_found"))
			bot.Send(msg)
		}
		return
	}
}

func HandleAdminState(bot *tgbotapi.BotAPI, message *tgbotapi.Message, state string) {
	userID := message.From.ID
	text := message.Text

	switch state {
	case StateWaitingMovieData:
		parts := strings.Split(text, "|")
		if len(parts) == 4 {
			movieID, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			title := strings.TrimSpace(parts[1])
			year, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
			url := strings.TrimSpace(parts[3])

			if err1 == nil && err2 == nil {
				if AddMovieToDB(movieID, title, year, url) {
					msg := tgbotapi.NewMessage(message.Chat.ID,
						fmt.Sprintf("✅ Kino muvaffaqiyatli qo'shildi!\n🎬 %s (%d)", title, year))
					bot.Send(msg)
				} else {
					msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Xato: Bu kod bazada mavjud.")
					bot.Send(msg)
				}
			} else {
				msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Noto'g'ri format.")
				bot.Send(msg)
			}
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Noto'g'ri format.")
			bot.Send(msg)
		}
		ClearUserState(userID)

	case StateWaitingDeleteMovieID:
		if IsNumeric(text) {
			movieID, _ := strconv.Atoi(text)
			movie, err := GetMovie(movieID)

			if err == nil {
				if DeleteMovie(movieID) {
					msg := tgbotapi.NewMessage(message.Chat.ID,
						fmt.Sprintf("✅ Kino muvaffaqiyatli o'chirildi!\n🎬 %s (%d)", movie.Title, movie.Year))
					bot.Send(msg)
				} else {
					msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Kino o'chirishda xatolik yuz berdi.")
					bot.Send(msg)
				}
			} else {
				msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Bunday kodli kino topilmadi.")
				bot.Send(msg)
			}
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Iltimos faqat raqamlardan iborat kino kodini yuboring.")
			bot.Send(msg)
		}
		ClearUserState(userID)

	case StateWaitingBanID:
		if IsNumeric(text) {
			targetID, _ := strconv.ParseInt(text, 10, 64)
			UpdateBanStatus(targetID, 1)
			msg := tgbotapi.NewMessage(message.Chat.ID, fmt.Sprintf("🚫 Foydalanuvchi %s bloklandi.", text))
			bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Iltimos faqat raqamlardan iborat ID yuboring.")
			bot.Send(msg)
		}
		ClearUserState(userID)

	case StateWaitingUnbanID:
		if IsNumeric(text) {
			targetID, _ := strconv.ParseInt(text, 10, 64)
			UpdateBanStatus(targetID, 0)
			msg := tgbotapi.NewMessage(message.Chat.ID, fmt.Sprintf("🔓 Foydalanuvchi %s blokdan ochildi.", text))
			bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Iltimos faqat raqamlardan iborat ID yuboring.")
			bot.Send(msg)
		}
		ClearUserState(userID)

	case StateWaitingSearchID:
		if IsNumeric(text) {
			targetID, _ := strconv.ParseInt(text, 10, 64)
			targetUser, err := GetUser(targetID)

			if err == nil {
				status := "Faol ✅"
				if targetUser.IsBanned == 1 {
					status = "Bloklangan 🚫"
				}

				langMap := map[string]string{
					"uz": "O'zbek",
					"ru": "Русский",
					"en": "English",
				}
				langName := langMap[targetUser.Language]
				if langName == "" {
					langName = "O'zbek"
				}

				username := targetUser.Username
				if username == "" {
					username = "Mavjud emas"
				} else {
					username = "@" + username
				}

				phone := targetUser.PhoneNumber
				if phone == "" {
					phone = "Yuborilmagan"
				}

				msgText := fmt.Sprintf(
					"🔍 **Foydalanuvchi topildi:**\n\n"+
						"🆔 ID: `%d`\n"+
						"👤 Ism: %s\n"+
						"🌐 Username: %s\n"+
						"🛡 Holat: %s\n"+
						"📞 Tel: %s\n"+
						"🌍 Til: %s\n"+
						"📅 Qo'shilgan: %s",
					targetUser.UserID, targetUser.FullName, username, status, phone, langName, targetUser.JoinedAt,
				)

				msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
				msg.ParseMode = "Markdown"
				bot.Send(msg)
			} else {
				msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Bazada bunday ID ga ega foydalanuvchi topilmadi.")
				bot.Send(msg)
			}
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Iltimos faqat ID raqamini yuboring.")
			bot.Send(msg)
		}
		ClearUserState(userID)

	case StateWaitingAdText:
		users := GetAllUsersList()
		success := 0

		for _, uid := range users {
			copyMsg := tgbotapi.NewCopyMessage(uid, message.Chat.ID, message.MessageID)
			_, err := bot.Send(copyMsg)
			if err == nil {
				success++
			}
			time.Sleep(50 * time.Millisecond)
		}

		msg := tgbotapi.NewMessage(message.Chat.ID,
			fmt.Sprintf("✅ Reklama yuborildi.\n📊 %d ta foydalanuvchiga muvaffaqiyatli yetkazildi.", success))
		bot.Send(msg)
		ClearUserState(userID)
	}
}

func HandleUsersList(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	users := GetAllUsersData()
	if len(users) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "Bazada foydalanuvchilar yo'q.")
		bot.Send(msg)
		return
	}

	msgText := "👥 **Foydalanuvchilar ro'yxati:**\n\n"
	limit := 50
	if len(users) < limit {
		limit = len(users)
	}

	for i := 0; i < limit; i++ {
		msgText += fmt.Sprintf("🆔 `%d` - %s\n", users[i].UserID, users[i].FullName)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	msg.ParseMode = "Markdown"
	bot.Send(msg)
}

func HandleMoviesList(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	movies := GetAllMovies()
	if len(movies) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "📭 Bazada kinolar yo'q.")
		bot.Send(msg)
		return
	}

	msgText := "🎬 **Kinolar ro'yxati:**\n\n"
	limit := 50
	if len(movies) < limit {
		limit = len(movies)
	}

	for i := 0; i < limit; i++ {
		msgText += fmt.Sprintf("🆔 `%d` - %s (%d)\n", movies[i].MovieID, movies[i].Title, movies[i].Year)
	}

	if len(movies) > 50 {
		msgText += fmt.Sprintf("\n... va yana %d ta kino", len(movies)-50)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	msg.ParseMode = "Markdown"
	bot.Send(msg)
}

func HandleDetailedStats(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	totalUsers, totalMovies, bannedUsers, todayUsers := GetFullStats()

	msgText := fmt.Sprintf(
		"📈 **Kengaytirilgan statistika:**\n\n"+
			"👥 Jami foydalanuvchilar: %d\n"+
			"🆕 Bugun qo'shilganlar: %d\n"+
			"🎬 Jami kinolar: %d\n"+
			"🚫 Bloklanganlar: %d",
		totalUsers, todayUsers, totalMovies, bannedUsers,
	)

	if bannedUsers > 0 {
		bannedUsersList := GetBannedUsers()
		msgText += "\n\n🚫 **Bloklangan foydalanuvchilar:**\n"

		limit := 20
		if len(bannedUsersList) < limit {
			limit = len(bannedUsersList)
		}

		for i := 0; i < limit; i++ {
			msgText += fmt.Sprintf("├ ID: `%d` - %s\n", bannedUsersList[i].UserID, bannedUsersList[i].FullName)
		}

		if bannedUsers > 20 {
			msgText += fmt.Sprintf("└ ... va yana %d ta\n", bannedUsers-20)
		}
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	msg.ParseMode = "Markdown"
	bot.Send(msg)
}
