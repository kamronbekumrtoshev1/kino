package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type User struct {
	UserID      int64
	Username    string
	FullName    string
	JoinedAt    string
	IsBanned    int
	PhoneNumber string
	Language    string
}

type Movie struct {
	MovieID   int
	Title     string
	Year      int
	URL       string
	CreatedAt string
}

type Favorite struct {
	ID      int
	UserID  int64
	MovieID int
}

func InitDB() {
	var err error
	db, err = sql.Open("sqlite3", "./bot_database.db")
	if err != nil {
		log.Fatal("Error opening database:", err)
	}

	// Create users table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			user_id INTEGER PRIMARY KEY,
			username TEXT,
			full_name TEXT,
			joined_at TEXT,
			is_banned INTEGER DEFAULT 0,
			phone_number TEXT,
			language TEXT DEFAULT 'uz'
		)
	`)
	if err != nil {
		log.Fatal("Error creating users table:", err)
	}

	// Create movies table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS movies (
			movie_id INTEGER PRIMARY KEY,
			title TEXT,
			year INTEGER,
			url TEXT,
			created_at TEXT
		)
	`)
	if err != nil {
		log.Fatal("Error creating movies table:", err)
	}

	// Create favorites table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS favorites (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			movie_id INTEGER,
			UNIQUE(user_id, movie_id)
		)
	`)
	if err != nil {
		log.Fatal("Error creating favorites table:", err)
	}

	log.Println("✅ Database initialized successfully")
}

func AddOrUpdateUser(userID int64, username, fullName string) {
	now := time.Now().Format("2006-01-02 15:04:05")

	_, err := db.Exec(`
		INSERT INTO users (user_id, username, full_name, joined_at, is_banned, language) 
		VALUES (?, ?, ?, ?, 0, 'uz')
		ON CONFLICT(user_id) DO UPDATE SET 
			username = excluded.username,
			full_name = excluded.full_name
	`, userID, username, fullName, now)

	if err != nil {
		log.Printf("Error adding/updating user %d: %v", userID, err)
	}
}

func SetUserLanguage(userID int64, lang string) {
	_, err := db.Exec("UPDATE users SET language = ? WHERE user_id = ?", lang, userID)
	if err != nil {
		log.Printf("Error setting language for user %d: %v", userID, err)
	}
}

func GetUserLanguage(userID int64) string {
	var lang string
	err := db.QueryRow("SELECT language FROM users WHERE user_id = ?", userID).Scan(&lang)
	if err != nil || lang == "" {
		return "uz"
	}
	return lang
}

func SavePhone(userID int64, phone string) {
	_, err := db.Exec("UPDATE users SET phone_number = ? WHERE user_id = ?", phone, userID)
	if err != nil {
		log.Printf("Error saving phone for user %d: %v", userID, err)
	}
}

func GetUser(userID int64) (*User, error) {
	user := &User{}
	err := db.QueryRow(`
		SELECT user_id, COALESCE(username, ''), full_name, joined_at, is_banned, 
		       COALESCE(phone_number, ''), COALESCE(language, 'uz')
		FROM users WHERE user_id = ?
	`, userID).Scan(&user.UserID, &user.Username, &user.FullName, &user.JoinedAt,
		&user.IsBanned, &user.PhoneNumber, &user.Language)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func UpdateBanStatus(userID int64, status int) {
	_, err := db.Exec("UPDATE users SET is_banned = ? WHERE user_id = ?", status, userID)
	if err != nil {
		log.Printf("Error updating ban status for user %d: %v", userID, err)
	}
}

func GetFullStats() (int, int, int, int) {
	var totalUsers, totalMovies, bannedUsers, todayUsers int

	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	db.QueryRow("SELECT COUNT(*) FROM movies").Scan(&totalMovies)
	db.QueryRow("SELECT COUNT(*) FROM users WHERE is_banned = 1").Scan(&bannedUsers)

	today := time.Now().Format("2006-01-02")
	db.QueryRow("SELECT COUNT(*) FROM users WHERE joined_at LIKE ?", today+"%").Scan(&todayUsers)

	return totalUsers, totalMovies, bannedUsers, todayUsers
}

func GetAllUsersData() []struct {
	UserID   int64
	FullName string
} {
	rows, err := db.Query("SELECT user_id, full_name FROM users")
	if err != nil {
		log.Printf("Error getting all users data: %v", err)
		return nil
	}
	defer rows.Close()

	var users []struct {
		UserID   int64
		FullName string
	}

	for rows.Next() {
		var u struct {
			UserID   int64
			FullName string
		}
		rows.Scan(&u.UserID, &u.FullName)
		users = append(users, u)
	}
	return users
}

func AddMovieToDB(movieID int, title string, year int, url string) bool {
	now := time.Now().Format("2006-01-02 15:04:05")
	_, err := db.Exec(`
		INSERT INTO movies (movie_id, title, year, url, created_at) 
		VALUES (?, ?, ?, ?, ?)
	`, movieID, title, year, url, now)

	return err == nil
}

func GetRandomMovie() (*Movie, error) {
	movie := &Movie{}
	err := db.QueryRow(`
		SELECT movie_id, title, year, url, created_at 
		FROM movies ORDER BY RANDOM() LIMIT 1
	`).Scan(&movie.MovieID, &movie.Title, &movie.Year, &movie.URL, &movie.CreatedAt)

	if err != nil {
		return nil, err
	}
	return movie, nil
}

func GetMovie(movieID int) (*Movie, error) {
	movie := &Movie{}
	err := db.QueryRow(`
		SELECT movie_id, title, year, url, created_at 
		FROM movies WHERE movie_id = ?
	`, movieID).Scan(&movie.MovieID, &movie.Title, &movie.Year, &movie.URL, &movie.CreatedAt)

	if err != nil {
		return nil, err
	}
	return movie, nil
}

func GetAllUsersList() []int64 {
	rows, err := db.Query("SELECT user_id FROM users WHERE is_banned = 0")
	if err != nil {
		log.Printf("Error getting users list: %v", err)
		return nil
	}
	defer rows.Close()

	var users []int64
	for rows.Next() {
		var userID int64
		rows.Scan(&userID)
		users = append(users, userID)
	}
	return users
}

func AddToFavorites(userID int64, movieID int) bool {
	_, err := db.Exec(`
		INSERT INTO favorites (user_id, movie_id) VALUES (?, ?)
	`, userID, movieID)

	return err == nil
}

func GetFavorites(userID int64) []struct {
	MovieID int
	Title   string
	Year    int
} {
	rows, err := db.Query(`
		SELECT m.movie_id, m.title, m.year 
		FROM favorites f 
		JOIN movies m ON f.movie_id = m.movie_id 
		WHERE f.user_id = ?
	`, userID)

	if err != nil {
		log.Printf("Error getting favorites for user %d: %v", userID, err)
		return nil
	}
	defer rows.Close()

	var favorites []struct {
		MovieID int
		Title   string
		Year    int
	}

	for rows.Next() {
		var fav struct {
			MovieID int
			Title   string
			Year    int
		}
		rows.Scan(&fav.MovieID, &fav.Title, &fav.Year)
		favorites = append(favorites, fav)
	}
	return favorites
}

func DeleteMovie(movieID int) bool {
	tx, err := db.Begin()
	if err != nil {
		return false
	}

	// Delete from favorites first
	_, err = tx.Exec("DELETE FROM favorites WHERE movie_id = ?", movieID)
	if err != nil {
		tx.Rollback()
		return false
	}

	// Delete movie
	_, err = tx.Exec("DELETE FROM movies WHERE movie_id = ?", movieID)
	if err != nil {
		tx.Rollback()
		return false
	}

	tx.Commit()
	return true
}

func GetAllMovies() []struct {
	MovieID int
	Title   string
	Year    int
} {
	rows, err := db.Query(`
		SELECT movie_id, title, year 
		FROM movies ORDER BY created_at DESC
	`)

	if err != nil {
		log.Printf("Error getting all movies: %v", err)
		return nil
	}
	defer rows.Close()

	var movies []struct {
		MovieID int
		Title   string
		Year    int
	}

	for rows.Next() {
		var m struct {
			MovieID int
			Title   string
			Year    int
		}
		rows.Scan(&m.MovieID, &m.Title, &m.Year)
		movies = append(movies, m)
	}
	return movies
}

func GetBannedUsers() []struct {
	UserID   int64
	FullName string
} {
	rows, err := db.Query(`
		SELECT user_id, full_name 
		FROM users WHERE is_banned = 1
	`)

	if err != nil {
		log.Printf("Error getting banned users: %v", err)
		return nil
	}
	defer rows.Close()

	var users []struct {
		UserID   int64
		FullName string
	}

	for rows.Next() {
		var u struct {
			UserID   int64
			FullName string
		}
		rows.Scan(&u.UserID, &u.FullName)
		users = append(users, u)
	}
	return users
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

// Helper function to format text with parameters
func FormatText(text string, params map[string]interface{}) string {
	result := text
	for key, value := range params {
		placeholder := fmt.Sprintf("{%s}", key)
		result = fmt.Sprintf("%s", replaceAll(result, placeholder, fmt.Sprint(value)))
	}
	return result
}

func replaceAll(s, old, new string) string {
	result := ""
	for {
		idx := indexOf(s, old)
		if idx == -1 {
			result += s
			break
		}
		result += s[:idx] + new
		s = s[idx+len(old):]
	}
	return result
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
