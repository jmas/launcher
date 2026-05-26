# Медіа-лаунчер

Програма для телевізора або ПК з пультом/клавіатурою: на екрані **список назв** (як Netflix або ігрова консоль), а не файловий менеджер. Обираєте пункт — відкривається підменю, відео або гра.

Усе налаштовується **текстовими JSON-файлами** у каталозі `content/` (можна тримати на флешці або віддавати по HTTP). Код лаунчера змінювати не обов’язково, щоб додати новий фільм чи пункт меню.

## Основні поняття

| Сутність | Що це | Навіщо |
|----------|--------|--------|
| **Лаунчер** | Програма `launcher` (екран Raylib) | Показує меню, читає JSON, викликає зовнішні програми |
| **Меню** | JSON-файл з `type: "menu"` | Один «екран» зі списком пунктів (заголовок, фон, кольори) |
| **Пункт меню** | Елемент у `items[]` | Те, що бачить користувач: назва + посилання `url` на **інший** JSON |
| **Файл за `url`** | Завжди JSON | Лаунчер відкриває його і вирішує: це знову меню чи команда на запуск |
| **Дескриптор** | JSON з `type`, напр. `video` або `nes_game` | Інструкція «що запустити»: посилання на відео, ROM, YouTube тощо |
| **Runner** | Скрипт `runners/<type>.sh` | Запускає mpv, емулятор тощо; лаунчер лише передає йому готовий дескриптор |

**Важливо:** у пункті меню **немає** поля «відкрити відео». Є лише `url` на JSON. Уже в тому JSON написано `type: "menu"` (ще один список) або `type: "video"` (запуск плеєра).

Приклад ланцюжка:

```
content/menu.json              → головний екран (3 розділи)
  «YouTube відео» → youtube/menu.json
  «Відео»         → videos/menu.json → videos/*.json → runners/video.sh
  «Ретро-ігри»    → nes/menu.json    → nes/*.json     → runners/nes_game.sh
```

Тексти кнопок і помилок — у `langs/`, не в `content/`.

## Швидкий старт

```bash
./scripts/install-all.sh      # залежності (macOS / Linux)
./scripts/fetch-content.sh    # меню та JSON з [launcher-content](https://github.com/jmas/launcher-content) → content/
./build.sh
./run.sh                      # те саме, що: ./launcher content/menu.json
```

Перевірити установку без змін у системі: `./scripts/check-deps.sh`

Окремо: `install-build-deps.sh`, `install-video.sh`, `install-nes-emulator.sh` (ROM для NES), `fetch-content-images.sh` (якщо потрібні додаткові іконки/фони).

## Запуск

```bash
./launcher content/menu.json
./launcher https://example.com/menu.json
```

Перший аргумент — **кореневе меню** (файл або URL). Без нього програма покаже підказку. `./run.sh` підставляє `content/menu.json` (або `LAUNCHER_MENU`, якщо задано) коли ви нічого не передали.

Щоб не експортувати змінні вручну, можна створити `.env` у корені репозиторію (див. `.env.example`) — `./run.sh` завантажить його автоматично.

**Керування:** ↑/↓ — вибір, Enter — відкрити, Esc — назад, цифри — перейти до пункту за номером, ↑+↓ разом — оновити меню з диска.

| Змінна | Навіщо |
|--------|--------|
| `LAUNCHER_MENU` | кореневе меню, якщо немає argv[1] |
| `LAUNCHER_LANG` | `uk` / `en` |
| `LAUNCHER_UI_SCALE` | масштаб UI (TV) |
| `LAUNCHER_BG_OPACITY` | непрозорість фону меню, 0…1 (перекриває `backgroundOpacity` у JSON) |
| `LAUNCHER_ALLOW_QUIT` | `1` (за замовч.) — вихід з launcher (Esc на корені, закриття вікна); `0` / `false` — вимкнути |
| `LAUNCHER_CLOSE_BEFORE_RUNNER` | `1` — закрити вікно перед mpv |
| `LAUNCHER_WINDOWED` | `1` / `true` — вікно замість fullscreen (за замовч. 1280×720; `LAUNCHER_WINDOW_W` / `LAUNCHER_WINDOW_H`) |
| `LAUNCHER_LOG_LEVEL` | `none` / `error` / `warn` / `info` (за замовч.) / `debug` / `trace` / `all` — Raylib TraceLog і майбутні `launcher:*` повідомлення; `LAUNCHER_DEBUG=1` ≈ `debug` |
| `LAUNCHER_REMOTE` | `1` (за замовч.) — HTTP у LAN, QR у меню (URL по IP), відтворення з телефона → mpv |
| `LAUNCHER_REMOTE_PORT` | HTTP-порт (за замовч. `80`; на Linux може знадобитися `sudo` або `8765`); `LAUNCHER_REMOTE=0` — вимкнути |
| `LAUNCHER_REMOTE_PIN` | PIN для веб-сторінки; порожньо — без захисту |
| `LAUNCHER_REMOTE_IFACE` | IP інтерфейсу для listen / адреси в QR |

Повний список: `src/config.go`, `src/log_level.go`.

## Документація

- **[JSON-контент](docs/content.md)** — меню, дескриптори, поля, відносні шляхи, каталог `content/`
- **[Runner-и](docs/runners.md)** — скрипти `runners/`, mpv і NES, коди виходу, `LAUNCHER_STATUS`
- **[WiFi setup](docs/wifi-setup.md)** — перше підключення до мережі через remote UI (образ для RPi / Buildroot)

## Що лежить у репозиторії

| Каталог | Для кого | Зміст |
|---------|----------|--------|
| `content/` | Редактор контенту | JSON меню (окремий репозиторій [launcher-content](https://github.com/jmas/launcher-content); `./scripts/fetch-content.sh`) |
| `runners/` | Інтеграція з програмами | Bash: mpv, RetroArch |
| `langs/` | Переклад UI | `uk.json`, `en.json` |
| `src/` | Розробка лаунчера | Go + Raylib |
| `scripts/` | Перша установка | Homebrew / apt, демо-ROM |

Після `./scripts/fetch-content.sh`: `content/menu.json`, `content/youtube/`, `content/nes/`.
