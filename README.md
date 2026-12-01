# gost — тренажёр синтаксиса Go

Браузерный тренажёр для практики синтаксиса Go. Задания генерируются случайно по выбранной теме, проверяются настоящим компилятором и тестами Go, а после сессии показывается статистика. Регистрации нет.

## Возможности

- 11 тематических разделов и общий режим «всё вперемешку»:
  переменные и типы, условия, циклы, функции, массивы и срезы, мапы,
  структуры, интерфейсы, указатели, ошибки, горутины и каналы.
- Около 70 шаблонов заданий: декларации, сигнатуры функций, структуры с методами,
  интерфейсы, работа с каналами и `sync`, свои типы ошибок и другое.
- Тренировка фиксированной длины: 5, 10, 15 или 20 заданий. Можно закончить досрочно.
- Вариант «∞» запускает бесконечную тренировку без прогресс-бара: показывается только счётчик пройденных заданий, завершить можно кнопкой «Завершить».
- Таймер на каждое задание, прогресс сессии и кнопка «Закончить тренировку».
- Проверка ответа: разбор AST, проверка требований, запуск `go test`
  (для задач с `sync` — дополнительно с `-race`).
- Подсветка синтаксиса Go, номера строк, автоотступы, `Tab` / `Shift+Tab`,
  `Ctrl/⌘ + Enter` для проверки.
- Тёмная минималистичная тема, адаптивная вёрстка.
- Без регистрации, аналитики и внешних CDN. Код компилируется во временной папке.

## Требования

- Go 1.24 или новее в `PATH` — нужен и для запуска сервера, и для проверки ответов.
- Любой современный браузер.

Для Docker/Vercel Go-тулчейн уже есть внутри образа.

## Архитектура и anonymous-сессии

Регистрации нет. При открытии страницы фронтенд создаёт anonymous-сессию через `POST /api/session`.

Сессии **stateless**: сервер не хранит их в памяти. Токен сессии подписан HMAC-SHA256 и содержит случайный ID, `clientKey`, IP, время создания и срок действия. Поэтому один и тот же токен работает на любом instance, после холодного старта и при scale-to-zero на Vercel.

- `sessionId` (подписанный токен) хранится в `sessionStorage`, `clientKey` — в `localStorage`.
- ID сессии детерминирован парой `clientKey + IP`: новая вкладка с тем же `clientKey` восстанавливает исходную сессию, а не создаёт бесконечный поток новых.
- `POST /api/check` и `GET /api/session` требуют `X-Gost-Session`; сервер сверяет `X-Gost-Client` с подписью, поэтому сессии не смешиваются.
- `POST /api/session/ping` продлевает токен; фронтенд сохраняет обновлённый токен. AFK-сессия помечается `idle`, но прогресс не теряется, пока страница открыта.
- При `pagehide` / закрытии вкладки отправляется `POST /api/session/close`, `sessionStorage` очищается. `pagehide` с `persisted=true` для BFCache сессию не закрывает.
- Срок жизни токена задаётся `GOST_SESSION_TTL` (по умолчанию `12h`) и продлевается пингом. Если токен истёк или подпись сменилась после redeploy, фронтенд один раз пересоздаёт сессию и повторяет запрос.
- Прогресс тренировки вообще не хранится на сервере — он остаётся в браузере. Поэтому потеря серверной сессии не стирает ответы.

Лимиты `GOST_MAX_SESSIONS`, `GOST_MAX_SESSIONS_PER_IP`, `GOST_SESSION_CREATES_PER_MINUTE_PER_IP` и rate limiter-ы **best-effort и per-instance**: в stateless-контейнере нет общего хранилища. Для глобальных лимитов на нескольких instance нужен Redis/Upstash или rate limiting на edge/WAF.

### Секрет подписи

В Docker-образ секрет генерируется на этапе сборки и зашивается через `-ldflags`, поэтому все instance одного deployment проверяют одни и те же токены. Переопределить можно переменной `GOST_SESSION_SECRET`. При локальном `go run .` без переменной секрет живёт только текущий процесс.

## Запуск локально

```bash
go run .
```

Сервер поднимется на `http://127.0.0.1:8787` и автоматически откроет браузер.
Остановить — `Ctrl+C`.

### Флаги

| Флаг | По умолчанию | Описание |
| --- | --- | --- |
| `-addr` | `PORT`, затем `GOST_ADDR`, затем `127.0.0.1:8787` | адрес сервера |
| `-open` | `true` локально, `false` на Vercel | открывать ли браузер |

Примеры:

```bash
go run . -open=false
go run . -addr=127.0.0.1:9000
```

Собрать отдельный бинарник:

```bash
go build -o gost .
./gost
```

## Деплой на Vercel

Проект рассчитан на **Vercel Container Runtime** (Beta, доступен на всех планах). Обычный Go Framework Preset не подходит: ему нужен Go-тулчейн во время запроса, а он есть только в контейнере.

1. Запушьте репозиторий на GitHub.
2. В Vercel: **Add New → Project → Import** этот репозиторий.
3. Framework Preset должен определиться как **Container** (за это отвечает `Dockerfile.vercel`). Если Vercel выбрал Go — переключите Framework на **Container** в настройках проекта.
4. В **Project Settings → Environment Variables** добавьте `PORT=8080`. Контейнер работает от non-root пользователя, поэтому лучше не занимать привилегированный порт 80; Vercel будет маршрутизировать трафик на `8080`.
5. При желании задайте `GOST_SESSION_SECRET` и другие переменные (см. ниже).
6. Deploy. Vercel соберёт `Dockerfile.vercel`, сохранит образ в Container Registry и запустит контейнер.

`vercel.json` не обязателен: `Dockerfile.vercel` явно выбирает Container preset. Рутовый `Dockerfile` остаётся для локального Docker/Compose.

### Что важно знать о Vercel

- Hobby: **2 GB / 1 vCPU**, максимум **300 s** на invocation. Встроенные лимиты проекта: проверка — до 120 s, команда `go` — до 90 s, одновременно 2 проверки на instance.
- Порт: Vercel по умолчанию ждёт сервер на `80`, но его можно переопределить переменной `PORT` (в инструкции выше — `8080`). Приложение читает `PORT` первым.
- Instance масштабируются автоматически и засыпают через **5 минут** без трафика. Первый запрос после сна — холодный старт.
- Первая проверка на холодном instance компилирует stdlib и `testing` (обычно 10–30 s на 1 vCPU). Дальше используется общий Go build cache instance, и проверки занимают доли секунды. Кеш живёт в `/tmp` и пропадает при scale-to-zero.
- Сессии stateless, поэтому холодный старт и несколько instance не ломают тренировку.
- Глобального общего состояния нет. Лимиты и счётчики — per-instance; для строгих глобальных лимитов подключите Redis/Upstash или используйте WAF/rate limiting Vercel.
- Container Registry хранит образ по цене $0.10/GB (документация Vercel); сам образ с Go-тулчейном занимает заметное место. Проверьте актуальные условия Hobby в dashboard.
- Vercel Functions принимают тело запроса до 4.5 MB; приложение дополнительно ограничивает код и тело запроса.

Если контейнер не отвечает, проверьте, что в Project Settings задан `PORT=8080` и сделан Redeploy. Приложение читает `PORT` и слушает `0.0.0.0:8080`; без `PORT` оно пытается занять `80`.

### Переменные окружения

| Переменная | По умолчанию | Назначение |
| --- | --- | --- |
| `GOST_SESSION_SECRET` | секрет из образа | стабильная подпись сессий; задайте для нескольких deployment |
| `GOST_SESSION_TTL` | `12h` | срок жизни токена |
| `GOST_MAX_SESSIONS_PER_IP` | `8` | best-effort лимит новых сессий на IP (на instance) |
| `GOST_SESSION_CREATES_PER_MINUTE_PER_IP` | `10` | rate limit создания сессий |
| `GOST_CHECKS_PER_MINUTE_PER_SESSION` | `60` | проверок в минуту на сессию |
| `GOST_CHECKS_PER_MINUTE_PER_IP` | `120` | проверок в минуту на IP |
| `GOST_MAX_CONCURRENT_CHECKS` | `8` (`2` на Vercel) | одновременных компиляций на instance |
| `GOST_MAX_CHECK_DURATION` | `30s` (`120s` на Vercel) | общий таймаут проверки |
| `GOST_COMMAND_TIMEOUT` | `25s` (`90s` на Vercel) | таймаут `go test` / `go build` |
| `GOST_MAX_CODE_BYTES` | `262144` | максимальный размер ответа |
| `GOST_TRUST_PROXY` | `false` (`true` на Vercel) | доверять `X-Forwarded-For/Proto` |

Полный список — в `docker-compose.yml` и `.env.example`.

## Как устроена проверка

1. Ответ пользователя дополняется до пакета `main` (если нужно) и разбирается парсером Go.
2. Проверяются AST-требования конкретного задания: имена, типы, сигнатуры,
   поля структур, методы, используемые конструкции (`switch`, `range`, `defer` и т. п.).
3. Для большинства заданий во временной папке создаётся модуль с тестовым файлом,
   и запускается `go test` (с таймаутом). Для задач на конкурентность — `go test -race`.
4. Задачи на объявление переменных и констант проверяются без сборки,
   чтобы не ловить ложные ошибки про неиспользуемые локальные переменные.

Каждая проверка получает отдельную временную папку с `HOME`, `TMPDIR` и `GOTMPDIR`.
`GOCACHE`/`GOMODCACHE` общие для instance — это сильно ускоряет повторные проверки.
`GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOWORK=off`, `GOENV=off` не дают
скачивать зависимости и менять toolchain.

Если `go` не найден, тренажёр сообщит об этом в интерфейсе.

## Структура проекта

```
main.go                     HTTP-сервер, API, встроенная статика
tasks.go                    темы, реестр генераторов, сборка сессии
templates_basic.go          переменные, условия, циклы
templates_data.go           функции, срезы, массивы, мапы
templates_types.go          структуры, интерфейсы, указатели, ошибки
templates_concurrency.go    горутины, каналы, sync
check.go                    разбор ответа и AST-проверки
run.go                      запуск go test / go build во временной папке
session.go                  stateless-сессии, HMAC-токены, IP, rate-limit helpers
session_secret.go           переменная для build-time секрета
security.go                 заголовки, same-origin, лимиты, семафоры
static/                     интерфейс: HTML, CSS, редактор, логика
Dockerfile                  локальный Docker/Compose
Dockerfile.vercel           Container Runtime для Vercel (порт 80 / $PORT)
docker-compose.yml          hardened single-instance deployment
```

## Docker

```bash
./deploy.sh
# или:
docker compose up -d --build
```

Открыть `http://127.0.0.1:8787`. `GOST_PORT` меняет внешний порт. Образ многостадийный, runtime содержит Go для проверки ответов, запуск от non-root, read-only rootfs, tmpfs для `/tmp`, `cap_drop=ALL`, `no-new-privileges`, лимиты PID/памяти/CPU.

Для нескольких replicas задайте одинаковый `GOST_SESSION_SECRET` (или используйте один и тот же собранный образ): токены stateless, но rate-limit счётчики всё равно per-instance.

## Защита и лимиты

Встроено: подписанные stateless-сессии; per-session/per-IP rate limits; per-session + global concurrency; request size/code size; JSON content-type; same-origin; security headers; recover; server timeouts; HTTP shutdown; `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOWORK=off`, `GOENV=off`; minimal child environment; per-check temp dirs; `go test` timeout; `-p=1`, `-parallel=1`, `GOMAXPROCS`; output cap; no network-install from checks.

Docker hardening: read-only FS, `tmpfs`, `cap_drop=ALL`, `no-new-privileges`, `pids_limit`, `mem_limit`, `memswap_limit`, `cpus`, non-root.

**Важно:** пользовательский Go-код исполняется. Даже с временной папкой, `GOPROXY=off`, таймаутами, Docker и изоляцией Vercel-контейнера это не полноценный per-check sandbox: код выполняется в том же контейнере, что и сервер, и может читать доступные ему файлы/переменные окружения. Для публичного multi-tenant сервиса с недоверенными пользователями нужен отдельный checker sandbox без сети, с read-only rootfs, отдельными UID, cgroups, seccomp, PID/memory/time limits и egress proxy. App-level rate limits не заменяют reverse proxy, WAF, TLS и egress blocking. `GOST_TRUST_PROXY=true` включайте только за доверенным proxy, который очищает `X-Forwarded-*` (на Vercel это делает платформа).

## Примечания

- Задания детерминированы парой `тема + seed`, поэтому проверка не зависит от пользователя.
- Прогресс сессии не теряется при AFK, пока страница открыта; после закрытия вкладки клиент удаляет токен.
- Сервер по умолчанию слушает loopback; для Docker/хостинга используется `GOST_ADDR=0.0.0.0:8787`, для Vercel — `$PORT` или `0.0.0.0:80`.
