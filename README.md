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
- Open and manage tabs per waiter, pay by round or full tab (cash/card)
- Round picker with categories, item variants, add-ons and free text notes
- Automatic ESC/POS receipt printing on round or tab payment (58mm and 80mm)
- Sales reporting with payment breakdown and date range picker
- PIN-based waiter authentication with session management
- Admin panel: items, categories, variants, addon groups, waiters, printer config
- Order history, CSV import/export, automatic database backup
- PWA support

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
| `ARDOISE_PRINTER_PAPER` | `80` | Thermal paper width in mm. Supported: `58`, `80` |
| `ARDOISE_PRINTER_ROUND_SCALE` | `1` | Receipt font scale for round receipts: `1` = normal, `2` = large |
| `ARDOISE_PRINTER_BLANK_LINES` | `0` | Blank lines printed after each receipt (0–10) |
| `ARDOISE_LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `ARDOISE_LOG_FILE` | *(empty)* | Log file path. Logs to stderr only if not set |
| `ARDOISE_BACKUP` | `true` | Enable database backup automation |
| `ARDOISE_BACKUP_DIR` | `/data/backup` | Directory where to write backups |
| `ARDOISE_BACKUP_INTERVAL` | `24h` | Interval between backups (Go duration string) |
| `ARDOISE_BACKUP_KEEP` | `7` | Number of backups to keep |

## CSV format
Items can be imported and exported via CSV. The format supports variants:
```csv
name,category,subcategory,price,variant,variant_price,is_default
Goudale,Beer,Bottle,350,25cl,350,1
Goudale,Beer,Bottle,350,33cl,450,0
Goudale,Beer,Bottle,350,50cl,680,0
Villa Chardonnay,Wine,White,350,Glass,350,1
Villa Chardonnay,Wine,White,350,Bottle,1800,0
Orangina,Soft,Fresh,360,,,
```

- Multiple rows with the same `name+category+subcategory` create one item with multiple variants
- `variant_price` empty means the variant inherits the item price
- `is_default=1` marks the variant shown with +/- buttons in the round picker
- Rows without a variant column are imported as simple items (backwards compatible)

## API
Some routes require an admin session. Log in once to get a token:
```sh
TOKEN=$(curl -s -X POST http://localhost:5678/login \
  -d "waiter_id=1&pin=1234" \
  -D - | grep -i set-cookie | grep -o 'session_token=[^;]*' | cut -d= -f2)
```

Then pass it as a Bearer token on every admin request:
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/items/1/toggle
```

### Tabs
List active tabs
```sh
curl http://localhost:5678/api/tabs
```

Get a tab with all rounds and items
```sh
curl http://localhost:5678/api/tabs/1
```

Create a tab
```sh
curl -X POST http://localhost:5678/api/tabs \
  -d "name=Terrace&waiter_id=1"
```

Close a tab
```sh
curl -X PATCH http://localhost:5678/api/tabs/1/close
```

Print a tab bill
```sh
curl -X POST http://localhost:5678/api/tabs/1/print
```

### Rounds
Create a round with optional variant, add-ons and note (triggers printer if configured)
```sh
curl -X POST http://localhost:5678/api/tabs/1/rounds \
  -H "Content-Type: application/json" \
  -d '{"waiter_id": 1, "items": [
    {"item_id": 1, "quantity": 2},
    {"item_id": 2, "variant_id": 3, "quantity": 1, "note": "no ice",
     "addons": [{"name": "Glass", "quantity": 1}]}
  ]}'
```

Create a round and a new tab simultaneously
```sh
curl -X POST http://localhost:5678/api/rounds \
  -H "Content-Type: application/json" \
  -d '{"tab_name": "Terrace", "waiter_id": 1, "items": [
    {"item_id": 1, "quantity": 2}
  ]}'
```

Mark a round as paid
```sh
curl -X PATCH http://localhost:5678/api/tabs/1/rounds/1/close
```

Cancel a round
```sh
curl -X DELETE http://localhost:5678/api/tabs/1/rounds/1
```

### Waiters
List waiters
```sh
curl http://localhost:5678/api/waiters
```

Create a waiter (returns the generated PIN once)
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/waiters \
  -d "name=Patrick"
# {"id":2,"name":"Patrick","pin":"4821"}
```

Reset a waiter's PIN (admin)
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/waiters/1/reset-pin
# {"name":"Patrick","pin":"7043"}
```

### Categories & Items
List categories
```sh
curl http://localhost:5678/api/categories
```

Create a category
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/categories \
  -d "name=Beer"
```

List subcategories for a category
```sh
curl http://localhost:5678/api/categories/1/subcategories
```

Create a subcategory
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/categories/1/subcategories \
  -d "name=Bottle"
```

List items (optionally filtered)
```sh
curl http://localhost:5678/api/items                              # all items
curl http://localhost:5678/api/items?category_id=1                # by category
curl "http://localhost:5678/api/items?category_id=1&sub_cat_id=2" # by subcategory
```

Create an item
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/items \
  -d "name=Pint&category_id=1&sub_cat_id=1&price=550"
```

### Admin
Toggle item availability
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/items/1/toggle
```

Update item name and price
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X PATCH http://localhost:5678/api/items/1 \
  -d "name=Pint&price=600"
```

Delete an item
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X DELETE http://localhost:5678/api/items/1
```

Toggle waiter admin status
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/waiters/1/toggle
```

Toggle waiter alphabetical sort preference
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/waiters/1/toggle-sort
```

Update waiter name
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X PATCH http://localhost:5678/api/waiters/1 \
  -d "name=Patrik"
```

Delete a waiter
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X DELETE http://localhost:5678/api/waiters/1
```

Update category name
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X PATCH http://localhost:5678/api/categories/1 \
  -d "name=Alcohol"
```

Delete a category
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X DELETE http://localhost:5678/api/categories/1
```

Update subcategory name
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X PATCH http://localhost:5678/api/categories/1/subcategories/1 \
  -d "name=Liquor"
```

Delete a subcategory
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X DELETE http://localhost:5678/api/categories/1/subcategories/1
```

Delete a closed tab
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X DELETE http://localhost:5678/api/tabs/1
```

### Variants
Create a variant (fixed price or modifier)
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/items/1/variants \
  -d "name=25cl&price=350"

curl -H "Authorization: Bearer $TOKEN" \
  -X POST http://localhost:5678/api/items/1/variants \
  -d "name=Double&price=*2"
```

Update a variant
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X PATCH http://localhost:5678/api/items/1/variants/1 \
  -d "name=25cl&price=400"
```

Set default variant
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X PATCH http://localhost:5678/api/items/1/variants/1/default
```

Clear default variant
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X DELETE http://localhost:5678/api/items/1/variants/default
```

Delete a variant
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X DELETE http://localhost:5678/api/items/1/variants/1
```

### Variant groups
Create a variant group
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/variant-groups \
  -d "name=Size"
```

Add an item to a variant group
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/variant-groups/1/items \
  -d "name=25cl&price=350"
```

Set default item in a variant group
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X PATCH http://localhost:5678/api/variant-groups/1/items/1/default
```

Link a variant group to an item
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/items/1/variant-groups/1/link
```

Unlink a variant group from an item
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X DELETE http://localhost:5678/api/items/1/variant-groups/1/link
```

### Addon groups
Create an addon group
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/addon-groups \
  -d "name=Extras"
```

Add an item to an addon group
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/addon-groups/1/items \
  -d "name=Ice"
```

Link an addon group to an item
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/items/1/addon-groups/1/link
```

Link an addon group to a subcategory
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/subcategories/1/addon-groups/1/link
```

### CSV
Export items as CSV
```sh
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:5678/api/csv/export -o items.csv
```

Import items from CSV
```sh
curl -H "Authorization: Bearer $TOKEN" \
	-X POST http://localhost:5678/api/csv/import \
  -F "file=@items.csv"
```

### Printer settings
Update printer settings live (takes effect immediately, persists across restarts)
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X PATCH http://localhost:5678/api/settings/printer \
  -d "ip=192.168.1.100&port=9100&paper_width=80&round_scale=1&blank_lines=2"
```

### Stats
Print stats recap (today / week / month)
```sh
curl -H "Authorization: Bearer $TOKEN" \
  -X POST "http://localhost:5678/api/stats/print?period=day"
curl -H "Authorization: Bearer $TOKEN" \
  -X POST "http://localhost:5678/api/stats/print?period=week"
curl -H "Authorization: Bearer $TOKEN" \
  -X POST "http://localhost:5678/api/stats/print?period=month"
```

## PIN recovery
If a waiter forgets their PIN, an admin can reset it from the waiter management
page. The new PIN is shown once.
If **all admin accounts are locked out**, recovery requires direct database access:
```sh
sqlite3 /path/to/ardoise.db "UPDATE waiters SET pin_hash = NULL WHERE name = 'Admin';"
```

Restart the app. It detects the missing hash, generates a new PIN, and logs it:
```
WARN generated PIN for waiter; note this down, it will not be shown again  waiter=Admin pin=XXXX
```

## HTTPS and PWA install
Installing Ardoise as an app (PWA) and any offline functionality both require
HTTPS. Browsers refuse to register a service worker on a plain HTTP origin,
and `localhost` only counts as secure when the device *is* the server.

### Simple (no HTTPS)
```sh
cp docker-compose.example.yml docker-compose.yml
docker compose up -d
```
PWA install and offline mode won't work, but everything else does.

### Caddy + Cloudflare
```sh
cp docker-compose.caddy.yml docker-compose.yml
cp Caddyfile.cloudflare Caddyfile
```

Fill in `ARDOISE_DOMAIN` and `CLOUDFLARE_API_TOKEN` in `docker-compose.yml`, then:
```sh
docker compose up -d
```

## License
AGPL-3.0 - see [LICENSE](LICENSE).

