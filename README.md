# House Price Chat (Go)

Веб-чат: кидаете ссылку на объявление → бот сравнивает с соседними и резюмирует.

## Локально (домашний ПК)

```bash
cd price-bot
cp .env.example .env
# если корпоративная сеть / прокси:
echo 'HOUSE_INSECURE_TLS=1' >> .env
./run.sh
```

Открыть: http://127.0.0.1:8000

Cookie можно вставить в поле внизу страницы — перезапуск не нужен.

## VPS

На VPS часто 403/EOF даже с cookie. Лучше запускать локально или через `HOUSE_PROXY`.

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
