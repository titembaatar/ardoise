<p align="center">
  <br/>
    <a href="https://opensource.org/license/agpl-v3">
      <img src="https://img.shields.io/badge/License-AGPL_v3-blue.svg?color=C8943A&style=for-the-badge&label=License&logoColor=E8E0D0&labelColor=E8E0D0" alt="License: AGPLv3">
    </a>
  <br/>
  <br/>
</p>

# ardoise
A self-hosted bar tab management app for small venues. Waiters open tabs, add
rounds of drinks, and orders print automatically to a thermal printer.
Built for simplicity, no cloud, no subscriptions.

## Features
- Open and manage tabs per waiter
- Add rounds of drinks with a category/subcategory item picker
- Automatic ESC/POS receipt printing on round submission
- Pay individual rounds or settle the full tab
- Admin panel to manage waiters, categories, subcategories and items
- Automatic database backup

## Quick start
```sh
git clone https://codeberg.org/titembaatar/ardoise
cd ardoise
docker compose up -d
```

The app will be available at `http://localhost:5678`.

## Configuration
All configuration is via environment variables. Set them in `docker-compose.yml` or your shell.

| Variable | Default | Description |
|---|---|---|
| `ARDOISE_BAR_NAME` | `ARDOISE` | Bar name shown in the UI and on receipts |
| `ARDOISE_PORT` | `5678` | HTTP port |
| `ARDOISE_DB_PATH` | `/data/ardoise.db` | SQLite database path |
| `ARDOISE_PRINTER_IP` | *(empty)* | Thermal printer IP, printing disabled if not set |
| `ARDOISE_PRINTER_PORT` | `9100` | Thermal printer TCP port |
| `ARDOISE_ADMIN_PASSWORD` | *(empty)* | Admin panel password, unprotected if not set |
| `ARDOISE_LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `ARDOISE_LOG_FILE` | *(empty)* | Log file path. Logs to stderr only if not set |
| `ARDOISE_BACKUP` | `true` | Enable database backup automation |
| `ARDOISE_BACKUP_DIR` | `/data/backup` | Directory where to backup the database |
| `ARDOISE_BACKUP_INTERVAL` | `24h` | Interval between backup (in hour) |
| `ARDOISE_BACKUP_KEEP` | `7` | Number of backups to keep |
