<p align="center">
  <img src="media/XsenderBot.gif" width="640" alt="XSenderBot GIF">
  <br>
  <a href="https://github.com/primeZdev/XSenderBot/releases" target="_blank">
    <img src="https://img.shields.io/github/v/release/primeZdev/XSenderBot?include_prereleases" alt="Release Version">
  </a>
  <a href="https://t.me/IranXDaily" target="_blank">
    <img src="https://img.shields.io/badge/Sponsor-IranXDaily-229ED9?logo=telegram&logoColor=white" alt="Sponsor">
  </a>
</p>

<h1 align="center">XSenderBot</h1>


A Go Telegram bot that watches configured X/Twitter accounts and forwards new posts to a Telegram channel.

## Sponsor

This project is sponsored by [IranXDaily](https://t.me/IranXDaily).

## Requirements
- Ubuntu 22.04/24.04 server
- Git
- Curl
- Go 1.25+

## Automatic setup on Ubuntu

Run these commands on the server:

```bash
sudo apt update && sudo apt install -y git curl wget

curl -fsSL https://go.dev/dl/go1.25.0.linux-amd64.tar.gz -o /tmp/go1.25.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf /tmp/go1.25.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

sudo mkdir -p /opt/xsenderbot
sudo chown -R $USER:$USER /opt/xsenderbot
cd /opt/xsenderbot

git clone https://github.com/primeZdev/XSenderBot.git .

cat > .env <<'EOF'
BOT_TOKEN=YOUR_TELEGRAM_BOT_TOKEN
ADMINS_IDS=123456789,987654321
CHANNEL_ID=-1001234567890
TIME_TO_SLEEP=20
EOF

go mod download
go build -o xsenderbot .

sudo cp xsenderbot.service /etc/systemd/system/xsenderbot.service
sudo systemctl daemon-reload
sudo systemctl enable xsenderbot
sudo systemctl start xsenderbot
```

## Update

```bash
cd /opt/xsenderbot
git pull
go mod download
go build -o xsenderbot .
sudo systemctl restart xsenderbot
```

## Check status

```bash
sudo systemctl status xsenderbot
sudo journalctl -u xsenderbot -f
```

## Restart / stop

```bash
sudo systemctl restart xsenderbot
sudo systemctl stop xsenderbot
```

## Notes
- The database is stored in `data/xsenderbot.db`.
- If a post contains images, they are sent as a Telegram photo/media album.
