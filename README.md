# 🎬 Telegram Kinochi Bot (Go)

Python versiyasidan to'liq Go dasturlash tiliga ko'chirilgan professional Telegram kinochi bot.

## 📋 Xususiyatlar

### Foydalanuvchi uchun:
- ✅ 3 til qo'llab-quvvatlash (O'zbek, Rus, Ingliz)
- ✅ Kanal obuna majburiyati (4 ta kanal)
- ✅ Telefon raqam verifikatsiyasi
- ✅ Kino kodi orqali qidirish
- ✅ Tasodifiy kino tavsiya
- ✅ Saqlangan kinolar (Favorites)
- ✅ Bot statistikasi
- ✅ Yordam bo'limi

### Admin uchun:
- ✅ Kino qo'shish/o'chirish
- ✅ Foydalanuvchilarni bloklash/blokdan ochish
- ✅ Foydalanuvchilar ro'yxati
- ✅ Kinolar ro'yxati
- ✅ Foydalanuvchini qidirish
- ✅ Batafsil statistika
- ✅ Ommaviy reklama yuborish

## 🛠 Texnologiyalar

- **Go 1.21+**
- **SQLite3** - Ma'lumotlar bazasi
- **telegram-bot-api/v5** - Telegram Bot API

## 📦 O'rnatish

### 1. Kerakli dasturlarni o'rnatish

```bash
# Go o'rnatish (agar o'rnatilmagan bo'lsa)
sudo apt update
sudo apt install golang-go

# SQLite3 o'rnatish
sudo apt install sqlite3 libsqlite3-dev

# GCC o'rnatish (SQLite3 uchun kerak)
sudo apt install gcc
```

### 2. Loyihani klonlash

```bash
git clone <repository-url>
cd movie-bot-go
```

### 3. Dependencies o'rnatish

```bash
go mod download
go mod tidy
```

### 4. Konfiguratsiya

`config.go` faylida quyidagilarni o'zgartiring:

```go
const (
    TOKEN   = "SIZNING_BOT_TOKEN"  // @BotFather dan olingan token
    ADMIN_ID = 123456789           // Sizning Telegram ID
)

var CHANNELS = []string{
    "@kanal1",
    "@kanal2",
    "@kanal3",
    "@kanal4",
}
```

## 🚀 Ishga tushirish

### Development rejimida:

```bash
go run .
```

### Production uchun build:

```bash
# Binary fayl yaratish
go build -o movie-bot

# Ishga tushirish
./movie-bot
```

### Optimallashtirilgan build:

```bash
# Kichikroq binary fayl
go build -ldflags="-s -w" -o movie-bot

# Ishga tushirish
./movie-bot
```

## 📁 Fayl Strukturasi

```
movie-bot-go/
├── main.go           # Asosiy bot fayli
├── config.go         # Bot konfiguratsiyasi
├── database.go       # Database funksiyalari
├── handlers.go       # Barcha handler funksiyalar
├── utils.go          # Yordamchi funksiyalar
├── texts.go          # Ko'p tillilik matnlari
├── go.mod            # Go dependencies
├── go.sum            # Dependencies checksums
├── bot_database.db   # SQLite database (avtomatik yaratiladi)
└── README.md         # Bu fayl
```

## 🗄 Database Schema

### Users jadval:
```sql
CREATE TABLE users (
    user_id INTEGER PRIMARY KEY,
    username TEXT,
    full_name TEXT,
    joined_at TEXT,
    is_banned INTEGER DEFAULT 0,
    phone_number TEXT,
    language TEXT DEFAULT 'uz'
)
```

### Movies jadval:
```sql
CREATE TABLE movies (
    movie_id INTEGER PRIMARY KEY,
    title TEXT,
    year INTEGER,
    url TEXT,
    created_at TEXT
)
```

### Favorites jadval:
```sql
CREATE TABLE favorites (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    movie_id INTEGER,
    UNIQUE(user_id, movie_id)
)
```

## 🔧 Systemd Service (Linux)

Bot ni server da doimiy ishlatish uchun:

1. Service fayl yaratish:
```bash
sudo nano /etc/systemd/system/movie-bot.service
```

2. Quyidagi konfiguratsiyani qo'shing:
```ini
[Unit]
Description=Telegram Movie Bot
After=network.target

[Service]
Type=simple
User=youruser
WorkingDirectory=/path/to/movie-bot-go
ExecStart=/path/to/movie-bot-go/movie-bot
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

3. Service ni ishga tushirish:
```bash
sudo systemctl daemon-reload
sudo systemctl enable movie-bot
sudo systemctl start movie-bot
sudo systemctl status movie-bot
```

4. Loglarni ko'rish:
```bash
sudo journalctl -u movie-bot -f
```

## 📝 Foydalanish

### Foydalanuvchi uchun:

1. `/start` - Botni boshlash
2. Tilni tanlash
3. Kanallarga obuna bo'lish
4. Telefon raqamni yuborish
5. Kino kodini yuborish yoki menyudan foydalanish

### Admin uchun:

1. "⚙️ Admin Panel" tugmasini bosish
2. Kerakli funksiyani tanlash
3. Ko'rsatmalarga rioya qilish

### Kino qo'shish formati:
```
Kod | Nomi | Yili | Link
```

Misol:
```
1001 | Terminator | 1984 | https://t.me/channel/1001
```

## 🐛 Debugging

### Loglarni yoqish:
```go
// main.go da
bot.Debug = true
```

### Database tekshirish:
```bash
sqlite3 bot_database.db

# Foydalanuvchilar soni
SELECT COUNT(*) FROM users;

# Kinolar soni
SELECT COUNT(*) FROM movies;

# Oxirgi 10 ta foydalanuvchi
SELECT * FROM users ORDER BY joined_at DESC LIMIT 10;
```

## ⚡ Performance

- Concurrency: Har bir update goroutine da ishlanadi
- Memory: ~10-20 MB RAM
- Database: SQLite3 (production da PostgreSQL tavsiya etiladi)
- Speed: 1000+ so'rov/soniya

## 🔒 Xavfsizlik

1. Bot tokenni hech qachon commit qilmang
2. Database faylini backup qiling
3. Production da HTTPS ishlatiladi
4. Rate limiting qo'shing (kerak bo'lsa)

## 📊 Monitoring

### Bot holatini tekshirish:
```bash
# Process running?
ps aux | grep movie-bot

# Memory usage
top -p $(pgrep movie-bot)

# Database size
du -h bot_database.db
```

## 🔄 Update qilish

```bash
# Pull latest changes
git pull

# Rebuild
go build -ldflags="-s -w" -o movie-bot

# Restart service
sudo systemctl restart movie-bot
```

## ❓ FAQ

**Q: Bot javob bermayapti?**
A: Service statusini tekshiring: `sudo systemctl status movie-bot`

**Q: Database error?**
A: Database faylga yozish huquqi borligini tekshiring

**Q: Memory leak?**
A: Go ning garbage collector avtomatik ishlaydi, lekin loglarni tekshiring

**Q: Kino qo'shilmayapti?**
A: Format to'g'ri ekanligini tekshiring: `Kod | Nomi | Yili | Link`

## 📞 Muammo bo'lsa

- Telegram: @kamronbekumrtoshevfront
- Issues: GitHub repository

## 📄 License

MIT License - bepul va ochiq

## 🎉 Minnatdorchilik

- Python versiyasi: Asl bot muallifi
- Go Telegram Bot API: github.com/go-telegram-bot-api/telegram-bot-api
- SQLite: sqlite.org

---

**Muvaffaqiyatli ishlatishni tilaymiz! 🚀**
