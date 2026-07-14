# Changelog

## v1.8.0

### Features
- **themes**: multiple selectable color themes (ardoise, everforest, kanagawa, sarnai), each with a light variant, stored per waiter and switchable instantly from the account page
- **themes**: light mode toggle, independent of the selected theme
- **ui**: cat/subcat bar sticky in the picker

### Fixes
- **offline**: self-host Fonts, Phosphor Icons, and htmx instead of loading them from CDNs. Cross-origin CDN requests return opaque responses to the service worker (no way to tell a cached success from a cached failure), which broke offline mode once the colorscheme feature
- **offline**: cache theme CSS and other new theme-related assets in the service worker shell cache; refresh cached pages when a waiter's settings change

### Refactor
- **css**: restructure main.css into three-layer token system, raw palette, semantic aliases and accent overrides

## v1.7.0

### Features
- **docker**: added docker-compose file with Caddy reverse proxy and Caddyfile. Renamed files to avoid conflict when pulling repo
- **live updates**: tabs list on `/` and a tab's own detail page now refresh automatically when changed from another device via a small in-process SSE hub
- **offline**: PWA offline mode. Rounds and new tabs can be created during connectivity drops and sync automatically on reconnect
- **offline**: IndexedDB-backed action queue with idempotent server-side replay
- **offline**: service worker caches app shell, tabs list, tab details, round page, and all picker fragments. Live cache stays current via SSE-driven sweeps
- **offline**: connectivity indicator in topbar. Icon, pending/failed counts, debounced offline detection via SSE state
- **offline**: pending tabs and rounds shown inline in the tabs list and tab detail page with provisional `~` totals
- **offline**: temp tab detail page accessible offline, rendered client-side from the queue
- **offline**: queue modal (tap the pill). View pending and failed actions, retry or discard failed ones
- **ui**: typed toasts with icons. `success`, `info`, `warn`, `danger` variants
- **printer**: add PrintTabCustomer. Items + total receipt without payment method
- **docker**: added timezone support to container

### Fixes
- **picker**: addon names with an apostrophe/quotes no longer get corrupted client-side. A redundant explicit `| js` template pipe was double-escaping on top of html/template's own automatic contextual escaping
- **csv**: export was missing addon groups linked at the subcategory level. `GetItemAddonGroups` only checks item-level links, so a group linked via `/api/subcategories/{id}/addon-groups/{id}/link` was invisible to export for every item in that subcategory. Now checks `GetSubCatAddonGroups` per item
- **ui**: buttons no longer wrap their label text onto a second line (`text-wrap: nowrap`)
- **docker**: removed the separate `ardoise_backup` volume. It was created with different ownership than `ardoise_data`, silently breaking scheduled backups
- **pwa**: manifest path corrected (`/static/manifest.json`); PWA now installable on Android/Chrome
- **printer**: remove item name truncation in round receipts
- **pwa**: add standard mobile-web-app-capable meta tag alongside the Apple-specific one
- **db**: move client_id column and unique index from schema.sql to migrations. Fixes startup crash on existing databases
- **printer**: apply toCP850 encoding in PrintStats and PrintDetailStats + typos

### Refactor
- **api**: removed `/api/admin` prefix; admin-only mutations now gated by `requireAdmin` middleware regardless of path
- **api**: subcategory routes nested under their parent category (`/api/categories/{id}/subcategories/{sub_cat_id}`), matching the existing create-route shape
- **templates**: replaced the single catch-all `templateData` struct with typed per-page structs; `render()` now buffers before writing so a failed template execution can't leak a partial response
- **templates**: deduplicated repeated fragment-rendering boilerplate into shared `render`/`renderFragment`/`renderStandalone` helpers
- **templates**: reorganized `web/templates/` by role instead of one flat list:
  - `layouts/` (shared chrome: `base.html`, `topbar.html` extracted from `base.html`, `navbar.html`)
  - `pages/`
  - `fragments/` (htmx-loaded partials only)
- **templates**: merged `admin.html` and `admin_section.html` into a single `pages/admin.html`
  - the admin menu and every admin section now share one shell, switching on whether `FragmentURL` is set
  - `adminSectionPage` renamed to `adminPage`
  - `AdminSectionData` renamed to `AdminPageData`
- **templates**: extracted `fragment/tabs_list.html` from `pages/tabs.html`
- **printer**: rename PrintTab -> PrintTabPaid, PrintDetailTab -> PrintTabDetails for clarity
- **tabs**: remove waiter selector from new tab modal, waiter is already known from the active session; wrap Nom label correctly for accessibility

## v1.6.0

### Features
- **auth**: PIN-based waiter login replacing the cookie and HTTP Basic Auth; server-side sessions, lockout after repeated failed attempts, self-service account page (change PIN, sort preference), admin PIN reset, Bearer token support for scripting
- **payments**: cash/card payment method tracked on tabs and rounds, with automatic receipt printing on payment
- **printer**: `PrintTab` grouped customer receipt and `PrintDetailTab` round-by-round detail receipt
- **printer**: auto-print receipt on round payment (`PrintRoundPaid`)
- **printer**: font size config per round receipt (`ARDOISE_PRINTER_ROUND_SCALE`)
- **admin**: printer settings (IP, port, paper width, round scale) stored in DB, editable from the UI without restart
- **stats**: payment method breakdown, full items list, detailed print recap (`PrintDetailStats`), custom date range picker
- **round**: basket expansion and per-round item editing (quantity, notes, add-ons)

### Fixes
- **stats**: total revenue now computed from rounds, not stale `tabs.total`
- **stats**: top items now group variants under their parent item
- **stats**: custom period date inputs no longer blank outside the "custom" tab
- **round**: confirmation prompt before settling a round's payment
- **layout**: FAB position now accounts for pages without a bottom nav bar
- **payments**: undefined payment method handled for backward compatibility
- **csv**: variant groups and addon groups now correctly exported and imported
- **printer**: better readability and truncate considers ARDOISE_PRINTER_ROUND_SIZE

## v1.5.0

### Refactor
- **web**: full CSS architecture overhaul; design tokens, BEM components, utility classes, no more inline styles
- **web**: HTMX fragment architecture; partial page swaps replacing full reloads throughout
- **web**: JS consolidated into focused files
- **admin**: navigation redesigned as a grid of cards, each section on its own dedicated page
- **admin**: all inline `<script>` blocks removed; logic moved to static JS files
- **round**: tab creation deferred until round is confirmed

### Features
- **variant groups**: create reusable variant groups (e.g. "Size" with 25cl/50cl) and link them to multiple items at once
- **variant groups**: changes to a group (add/rename/delete variant) propagate automatically to all linked items
- **variant groups**: set a default variant on a group, applied automatically when linking to items with no existing default
- **variant groups**: price modifier support (`+100`, `-50`, `*2`) in addition to fixed prices
- **addon groups**: create reusable addon groups and link them to items or subcategories
- **addon groups**: subcategory-level links apply to all items in that subcategory
- **round page**: free add-ons per round item (Ice Cube, Glasses...); accessible via the note button
- **round page**: rename an active tab directly from the tab page
- **history**: cancel an individual round from the tab page (admin only)
- **admin waiters**: toggle buttons (admin, sort) displayed as a labeled grid per waiter card
- **admin categories**: collapsible subcategory sections with inline addon group linking
- **admin items**: cat/subcat filter bar with inline variant and addon group management

### Fixes
- **variant**: price modifiers (`*2`, `+100`) now correctly computed in basket total and item picker display
- **variant**: unlinking a variant group no longer fails when variants have been previously ordered
- **variant**: clearing an item default variant now restores the variant group default if one exists
- **round**: auto-focus on tab name input when opening the creation modal
- **round**: addon tray no longer auto-opens when adding an item

## v1.4.0

### Features
- **round**: item notes, which are free text per round item, shown on tab, history and receipt
- **config**: paper width config via `ARDOISE_PRINTER_PAPER=58` or `80` (default)

### Fixes
- zero price items now allowed (free items, staff drinks)
- smart quotes and apostrophes now print correctly on thermal printer
- admin waiters bypass the password prompt automatically
- price inputs reject negative values at the browser level

## v1.3.0

### Features
- **history**: delete closed tabs (admin only)
- **admin**: edit category names
- **admin**: edit subcategory names
- **admin**: edit waiter names

## v1.2.1

### Fixes
- variants now sorted alphabetically, default variant stays first
- fixed double subcat bar appearing when clicking `Tous` in admin items
- fixed variant edit cancel button size inconsistent with confirm button

## v1.2.0

### Features
- **items**: sort alphabetically per waiter preference

## v1.1.0

### Features
- **variants**: items can have variants (sizes, flavours, formats) with optional default
- **variants**: tap item name in picker to expand and select a non-default variant
- **variants**: basket tracks item+variant pairs independently
- **variants**: variant name printed on receipts
- **admin**: inline variant management per item (add, edit, delete, set default)
- **csv**: new columns `variant`, `variant_price`, `is_default`, export includes variants, import creates them; backwards compatible

### Fixes
- item delete shows a clear error if the item has been ordered

## v1.0.0

### Features
- tab and round management for waiters
- ESC/POS thermal printer support (print round, print tab)
- admin panel; waiter, category, subcategory and item management
- CSV import/export for items
- order history
- sales statistics with thermal print recap
- database backup
- PWA support
