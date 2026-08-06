# House Price Chat (Go)

Веб-чат: кидаете ссылку на объявление → бот сравнивает с соседними и резюмирует.

## Как запускать

```bash
cd ~/house-price-bot
cp .env.example .env
go run ./cmd/server
```

Открыть: http://localhost:8000

Docker:

```bash
cp .env.example .env
docker compose up --build -d
```

## Про капчу

Это не обход капчи. HTTP-запрос с Chrome User-Agent часто отдаёт HTML.
С IP виртуалки сайт чаще показывает капчу.

Если поймали капчу:

1. Откройте сайт объявлений в браузере и пройдите проверку.
2. DevTools → Network → любой запрос → Request Headers → `cookie`.
3. Вставьте значение в `.env`:

```bash
HOUSE_COOKIE="ваш_cookie_целиком"
```

4. Перезапустите сервис.

Опционально:
- `HOUSE_PROXY=http://user:pass@host:port`
- `HOUSE_INSECURE_TLS=1` — только если корпоративный MITM ломает TLS

## API

`POST /api/chat`

```json
{"message":"https://.../sale/flat/331438749/"}
```

В `.env` задайте `HOUSE_BASE_URL` на сайт объявлений.
