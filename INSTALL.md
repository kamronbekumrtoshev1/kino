# 📥 Batafsil O'rnatish Qo'llanmasi

## Ubuntu/Debian Server

### 1. Serverga ulanish
```bash
ssh user@your-server-ip
```

### 2. Tizimni yangilash
```bash
sudo apt update
sudo apt upgrade -y
```

### 3. Go o'rnatish
```bash
# Go 1.21 ni o'rnatish
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# PATH ga qo'shish
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Tekshirish
go version
```

### 4. Kerakli kutubxonalar
```bash
sudo apt install -y gcc sqlite3 libsqlite3-dev git make
```

### 5. Loyihani klonlash
```bash
cd ~
git clone <your-repository-url> movie-bot-go
cd movie-bot-go
```

### 6. Konfiguratsiya
```bash
nano config.go
```

Quyidagilarni o'zgartiring:
```go
const (
    TOKEN   = "YOUR_BOT_TOKEN_HERE"
    ADMIN_ID = YOUR_TELEGRAM_ID
)

var CHANNELS = []string{
    "@your_channel_1",
    "@your_channel_2",
    "@your_channel_3",
    "@your_channel_4",
}
```

Saqlash: `Ctrl + X`, keyin `Y`, keyin `Enter`

### 7. Dependencies o'rnatish
```bash
go mod download
go mod tidy
```

### 8. Build qilish
```bash
make build
# yoki
go build -ldflags="-s -w" -o movie-bot .
```

### 9. Test ishga tushirish
```bash
./movie-bot
```

Agar hammasi yaxshi ishlasa: `Ctrl + C` bilan to'xtating

### 10. Systemd Service yaratish

Service fayl yaratish:
```bash
sudo nano /etc/systemd/system/movie-bot.service
```

Quyidagini yozing:
```ini
[Unit]
Description=Telegram Movie Bot
After=network.target

[Service]
Type=simple
User=YOUR_USERNAME
WorkingDirectory=/home/YOUR_USERNAME/movie-bot-go
ExecStart=/home/YOUR_USERNAME/movie-bot-go/movie-bot
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

**E'tibor:** `YOUR_USERNAME` ni o'z username ingiz bilan almashtiring!

### 11. Service ni yoqish va ishga tushirish
```bash
sudo systemctl daemon-reload
sudo systemctl enable movie-bot
sudo systemctl start movie-bot
```

### 12. Holatni tekshirish
```bash
sudo systemctl status movie-bot
```

### 13. Loglarni ko'rish
```bash
# Real-time loglar
sudo journalctl -u movie-bot -f

# Oxirgi 100 ta log
sudo journalctl -u movie-bot -n 100

# Bugungi loglar
sudo journalctl -u movie-bot --since today
```

## 🐳 Docker bilan O'rnatish

### 1. Docker o'rnatish
```bash
# Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Docker Compose
sudo apt install docker-compose -y

# Foydalanuvchini Docker guruhiga qo'shish
sudo usermod -aG docker $USER
newgrp docker
```

### 2. Loyihani tayyorlash
```bash
cd ~/movie-bot-go
nano config.go  # Konfiguratsiya qilish
```

### 3. Docker image yaratish
```bash
docker build -t telegram-movie-bot .
```

### 4. Docker Compose bilan ishga tushirish
```bash
docker-compose up -d
```

### 5. Loglarni ko'rish
```bash
docker-compose logs -f
```

### 6. To'xtatish
```bash
docker-compose down
```

## Windows

### 1. Go o'rnatish
1. https://go.dev/dl/ dan Windows installer yuklab oling
2. O'rnatib, terminal ni qayta oching
3. Tekshirish: `go version`

### 2. Git o'rnatish
1. https://git-scm.com/download/win dan yuklab oling
2. O'rnatish

### 3. GCC o'rnatish (SQLite uchun)
1. https://jmeubank.github.io/tdm-gcc/ dan TDM-GCC yuklab oling
2. O'rnatish

### 4. Loyihani klonlash
```bash
git clone <repository-url>
cd movie-bot-go
```

### 5. Konfiguratsiya
`config.go` faylini matn muharririda oching va sozlang

### 6. Build va ishga tushirish
```bash
go mod download
go build -o movie-bot.exe
movie-bot.exe
```

## macOS

### 1. Homebrew o'rnatish
```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

### 2. Go o'rnatish
```bash
brew install go
```

### 3. Loyihani tayyorlash
```bash
git clone <repository-url>
cd movie-bot-go
nano config.go  # Sozlash
```

### 4. Ishga tushirish
```bash
go mod download
go build -o movie-bot
./movie-bot
```

## 🔧 Muammolarni Hal Qilish

### "gcc: command not found"
```bash
# Ubuntu/Debian
sudo apt install gcc

# macOS
xcode-select --install

# Windows
TDM-GCC o'rnatish
```

### "cannot find package"
```bash
go mod download
go mod tidy
```

### "database is locked"
```bash
# Database faylini o'chirish va qayta yaratish
rm bot_database.db
./movie-bot
```

### Bot javob bermayapti
```bash
# Service holatini tekshirish
sudo systemctl status movie-bot

# Loglarni ko'rish
sudo journalctl -u movie-bot -n 50

# Qayta ishga tushirish
sudo systemctl restart movie-bot
```

### Port band
Bot HTTP port ishlatmaydi, faqat Telegram API bilan ishlaydi.

## 📊 Monitoring

### Resource ishlatilishini ko'rish
```bash
# CPU va RAM
top -p $(pgrep movie-bot)

# yoki
htop

# Database hajmi
du -h bot_database.db
```

### Database Backup
```bash
# Backup yaratish
sqlite3 bot_database.db ".backup backup_$(date +%Y%m%d).db"

# Cron job qo'shish (har kuni 3:00 da)
crontab -e

# Quyidagini qo'shing:
0 3 * * * cd /home/YOUR_USERNAME/movie-bot-go && sqlite3 bot_database.db ".backup backup_$(date +\%Y\%m\%d).db"
```

## 🚀 Production Tayyor

1. ✅ Systemd service o'rnatildi
2. ✅ Auto-restart yoqildi
3. ✅ Logging sozlandi
4. ✅ Backup o'rnatildi
5. ✅ Monitoring qo'shildi

Bot endi to'liq tayyor! 🎉

## ⚠️ Xavfsizlik

1. **Token ni maxfiy saqlang**
   - `.env` fayliga yozing
   - Git ga commit qilmang
   - Server da chmod 600 qiling

2. **Firewall sozlash**
```bash
sudo ufw enable
sudo ufw allow ssh
```

3. **SSH kalit bilan kirish**
```bash
ssh-keygen -t rsa -b 4096
ssh-copy-id user@server
```

4. **Database backup**
Har kuni avtomatik backup oling

## 📞 Yordam

Muammo yuzaga kelsa:
- GitHub Issues
- Telegram: @kamronbekumrtoshevfront

---

**Muvaffaqiyatli o'rnatish! 🎊**
