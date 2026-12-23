# gost — тренажёр синтаксиса Go

Веб-тренажёр для практики Go: задания хранятся отдельными JSON-файлами, ответ проверяется разбором AST и запуском тестов в приватном инстансе Go Playground (для локальной разработки допустим публичный). Регистрации нет.

Текущая версия: **2.2.0** (см. [CHANGELOG.md](CHANGELOG.md) — включая breaking changes 2.1.0: обязательные `GOST_SESSION_SECRET` и приватный `GOST_PLAYGROUND_URL` в проде, подписанные билеты заданий).

## Возможности

- 12 разделов: переменные и типы, условия, циклы, функции, срезы и массивы, мапы, структуры, интерфейсы, указатели, ошибки, горутины и каналы, сложность алгоритмов — плюс смешанная тренировка.
- 159 шаблонов заданий; имена, числа и строки подставляются по паре `тема + seed`, поэтому одно и то же задание каждый раз выглядит по-новому.
- Разделы и задания — обычные директории и JSON-шаблоны: новый раздел добавляется папкой, без правок кода. Тип раздела задаётся в `topic.json`: `code` (по умолчанию), `quiz` или `text`.
- Тренировка на 5, 10, 15, 20 или бесконечное число заданий; таймер, прогресс и статистика.
- Проверка требований по AST (`go/parser`, `go/types`) и запуск тестов в [Go Playground](https://play.golang.org).
- Редактор с подсветкой Go.
- Свободный редактор без задания и таймера: произвольный код запускается кнопкой терминала на стартовом экране.
- Прогресс тренировки и черновик кода переживают перезагрузку страницы.
- Тёмная адаптивная тема без внешних CDN и аналитики.

## Стек

- **Backend:** Go 1.25+, только стандартная библиотека: `net/http`, `embed`, `go/parser`, `go/types`, HTTP-клиент песочницы за интерфейсом `Executor` (и минимальный RESP-клиент для опционального Redis).
- **Frontend:** HTML, CSS и vanilla JavaScript, встроенные в бинарник через `embed`.
- **Проверка кода:** статический анализ локально, компиляция и тесты — в приватном инстансе Go Playground (`GOST_PLAYGROUND_URL`). Локальный Go-тулчейн в рантайме не нужен. Circuit breaker защищает от недоступной песочницы: такие ответы имеют статус `unavailable` и не засчитываются студенту как ошибки.
- **Сессии:** stateless, HMAC-SHA256-подписанные токены с поколениями и отзывом; задания выдаются с подписанными билетами (`topic+seed+session`), поэтому `/api/check` не принимает произвольные задания от клиента.

## Запуск

Нужен Go 1.25 или новее в `PATH`. Локальный запуск — development-режим: публичный Playground и эфемерный секрет сессии допустимы без настройки.

```bash
go run .
```

Сервер откроется на `http://127.0.0.1:8787`. Отключить браузер: `go run . -open=false`. Собрать бинарник: `go build -o gost .`.

Задания встроены в бинарник. Чтобы работать с внешним каталогом, укажи его флагом или переменной окружения:

```bash
go run . -tasks ./tasks
GOST_TASKS_DIR=./tasks go run .
```

## Формат заданий

Разделы — это директории внутри `tasks/`. Чтобы добавить раздел, создай папку с JSON-шаблонами; чтобы удалить — удали папку. Отдельного списка тем нет. При запуске с `-tasks ./tasks` изменения подхватываются после перезапуска сервера; без флага задания берутся из встроенной копии и требуют пересборки.

```
tasks/
  <topic>/topic.json               необязательные название, тег и порядок
  <topic>/<slug>.json              шаблон задания
  <topic>/testdata/<slug>_test.go  необязательные тесты (тоже шаблон)
```

`topic.json` можно не создавать — тогда название соберётся из имени директории, а тип будет `code`. Доступные поля: `title`, `tag`, `description`, `type`, `order`. `type` — один из `code`, `quiz`, `text` (по умолчанию `code`); все задания раздела должны соответствовать его типу. Разделы сортируются по `order`, затем по имени. Отдельной директории у смешанной тренировки нет: её задания случайно берутся из любых разделов (имя `mixed` зарезервировано в коде и не должно совпадать с именем папки; в смешанной тренировке могут встретиться задания всех типов). Раздел без JSON-шаблонов — ошибка при старте, чтобы опечатка в имени папки не осталась незамеченной.

Шаблон задания с кодом (`type: code`):

```json
{
  "difficulty": 1,
  "prompt": "Объяви переменную `{{name}}` типа `{{kind}}` со значением `{{value}}`.",
  "requirements": ["Имя — `{{name}}`.", "Значение — `{{value}}`."],
  "checks": [
    {"kind": "var", "name": "{{name}}", "type": "{{kind}}", "value": "{{value}}"}
  ],
  "values": [
    {"name": {"$pick": ["count", "total"]}, "kind": "int", "value": {"$int": [1, 999]}},
    {"name": {"$pick": ["greeting", "owner"]}, "kind": "string", "value": {"$string": ["Ada", "Grace"]}}
  ]
}
```

Шаблон вопроса с вариантами ответа (`type: quiz`):

```json
{
  "prompt": "Что делает `append`?",
  "options": ["Добавляет элемент в срез", "Удаляет элемент", "Копирует срез"],
  "correct": [0],
  "explanation": "`append` возвращает срез с добавленными элементами."
}
```

`correct` — массив индексов правильных вариантов (несколько индексов включают множественный выбор), `options` должны быть уникальными, `explanation` показывается после верного ответа. Правильные ответы в JSON задания клиенту не отправляются.

Шаблон задания со свободным ответом (`type: text`):

```json
{
  "prompt": "Оцени временную сложность линейного поиска.",
  "requirements": ["Ответ в формате `O(...)`."],
  "snippet": "func Search(a []int, x int) int { /* ... */ }",
  "answers": ["O(n)", "O(N)"],
  "format": "^[Oo]\\(.+\\)$",
  "formatError": "Ответ должен быть в формате `O(n)`.",
  "placeholder": "O(...)",
  "explanation": "В худшем случае просматриваются все n элементов."
}
```

`answers` — допустимые ответы (сравнение без учёта регистра и пробелов, обрамляющие кавычки и бэктики игнорируются), `format` — необязательное регулярное выражение для проверки формы ответа (все `answers` должны ему соответствовать), `snippet` — необязательный пример кода. Для разделов `quiz` и `text` запрещены поля `checks`, `testFile`, `skipCompile`; для `code` — поля других типов. Все ошибки схемы ловятся при старте.

`{{key}}` можно использовать в `prompt`, `requirements`, `options`, `snippet`, `placeholder`, `answers`, `explanation`, `starter`, `checks` и тестовом файле (кроме `format`/`formatError`). Каждый элемент `values` — полный набор подстановок; seed выбирает набор, затем разыгрывает директивы. Литералы вставляются как есть, а вместо значения можно указать директиву:

| Директива | Пример | Результат |
|---|---|---|
| `$int` | `{"$int": [1, 100]}` | случайное целое в диапазоне |
| `$float` | `{"$float": [0.5, 9.5]}` | случайное число |
| `$bool` | `{"$bool": [true, false]}` | `true` или `false` |
| `$pick` | `{"$pick": ["Age", "Score"]}` | одно из значений без кавычек |
| `$string` | `{"$string": ["Go", "Gopher"]}` | строковый литерал в кавычках |
| `$sliceInt` | `{"min": 1, "max": 9, "countMin": 3, "countMax": 5}` | литерал `[]int{...}` |

Все ключи шаблона должны быть покрыты в каждом наборе `values` — это проверяется при старте. Шаблоны без подстановок компилируются один раз и дальше не рендерятся.

В `code`-заданиях поля `testFile`, `skipCompile` и `checks` необязательны (но хотя бы одна проверка нужна). Если задание требует переменную внутри `main` и не может компилироваться без неиспользуемых переменных, поставь `"skipCompile": true` — тогда хватит AST-проверок. Если тестов нет, Playground проверяет только компиляцию. Раздел `complexity` («Сложность алгоритмов») содержит 30 заданий `text` с Go-примерами и ответом вида `O(n)` — на время и дополнительную память.

Все JSON, наборы значений и тесты читаются и проверяются один раз при старте. В памяти остаётся готовый реестр с уже скомпилированными проверками, поэтому запросы не разбирают файлы заново.

### Виды проверок

`checks` — массив декларативных правил. Поддерживаются:

- `var`, `const`, `shortVar`, `varExists` — объявления, константы и короткие объявления;
- `func`, `method` — сигнатуры функций и методов (`pointer: true` для указательного получателя);
- `struct`, `embedded`, `interface`, `typeExists` — структуры, встраивание, интерфейсы и типы;
- `node` — обязательная конструкция в функции или методе (`if`, `switch`, `typeswitch`, `for`, `range`, `go`, `select`, `chan`, `funclit`, `slice`, `and`, `defer`, `label`, `goto`, `typeassert`, `fallthrough`, `composite`);
- `call`, `builtin`, `methodCall` — вызовы пакетов, встроенных функций и методов;
- `recursion`, `commaOK`, `mapType`, `formatW` — рекурсия, `value, ok := m[key]`, тип мапы и глагол `%w`.

## Как проверяется ответ

1. Код разбирается локально; AST-проверки дают точные подсказки о пропущенных требованиях.
2. Если статические проверки пройдены, решение и тест задания отправляются в песочницу как многофайловый txtar-архив.
3. Песочница собирает программу и запускает `go test`; ошибки компиляции и падения тестов возвращаются в интерфейс (`status: failed`). Недоступность песочницы, её таймауты сборки под нагрузкой и открытый circuit breaker возвращаются как `status: unavailable` — попытка не засчитывается.
4. Ответы `quiz` и `text` проверяются локально по подписанному билету, без обращения к песочнице; правильные ответы и объяснения хранятся только на сервере и приходят в результате проверки. `POST /api/check` принимает `code` (тип `code`), `selected` (массив индексов для `quiz`) или `answer` (строка для `text`).
5. Одинаковые `code`-ответы кешируются (успехи и детерминированные ошибки компиляции), а параллельные одинаковые проверки объединяются singleflight-ом, чтобы повторная проверка не ходила в сеть.

Песочница ограничивает время сборки и запуска и не поддерживает `-race`, поэтому задания на конкурентность проверяют использование `go`, каналов, `select`, `sync.WaitGroup`, `sync.Once` и `sync/atomic` статически.

## Настройки

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `GOST_ADDR` | `127.0.0.1:8787` | адрес сервера |
| `GOST_TASKS_DIR` | встроенные задания | внешний каталог с заданиями |
| `GOST_PLAYGROUND_URL` | `https://play.golang.org` (dev) | адрес песочницы; в проде — приватный инстанс обязателен |
| `GOST_PLAYGROUND_TIMEOUT` | `25s` | таймаут запроса в Playground |
| `GOST_PLAYGROUND_ATTEMPTS` | `2` | повторы при сетевых ошибках и 5xx |
| `GOST_MAX_CHECK_DURATION` | `40s` | общий таймаут проверки |
| `GOST_MAX_CONCURRENT_CHECKS` | `8` | одновременных проверок |
| `GOST_RESULT_CACHE_SIZE` | `512` | размер кеша результатов |
| `GOST_RESULT_CACHE_TTL` | `10m` | время жизни записи кеша |
| `GOST_SESSION_SECRET` | — (в проде обязателен, ≥32 символов; Vercel-образ генерирует на деплой сам) | подпись сессионных токенов и билетов заданий |
| `GOST_ENV` | `development` | `production` включает строгую валидацию при старте |
| `GOST_ALLOW_PUBLIC_PLAYGROUND` | `false` | разрешить публичный play.golang.org в проде (не рекомендуется) |
| `GOST_REDIS_ADDR` | — | `host:port` или `redis://...`: общие rate limiter'ы между репликами |
| `GOST_CHECK_QUEUE_TIMEOUT` | `5s` | сколько ждать слот проверки вместо мгновенного 429 |

Остальные лимиты (`GOST_MAX_SESSIONS`, `GOST_MAX_CODE_BYTES`, rate limits) перечислены в `.env.example`. В production-режиме сервер не стартует без длинного секрета (env или сгенерированного в Vercel-образе) и с публичным Playground без явного opt-in.

## Структура

```
main.go                 HTTP-сервер, API, билеты заданий, встроенная статика
config.go               версия, валидация окружения (production guardrails)
tasks.go                загрузка реестра, типы разделов (code/quiz/text), выбор задания
template.go             подстановки {{key}} и директивы рандомизации
checks_compile.go       декларативные проверки из JSON
check.go                AST- и go/types-проверки (fail-closed)
checker.go              AST + Executor, статус unavailable, кеш, singleflight
playground.go           Executor-интерфейс, клиент песочницы, circuit breaker
redis.go                минимальный RESP-клиент и общий rate limiter
cache.go                LRU-кеш результатов
session.go              stateless-сессии, HMAC-токены, отзыв, билеты, IP-лимиты
security.go             заголовки, same-origin, request log, лимитеры, семафоры
gzip.go                 gzip для статики
tasks/                  разделы-директории, JSON-шаблоны и тесты
static/                 frontend: index.html, styles.css, app.js, editor.js
Dockerfile              сборка и запуск в Docker (секреты только из env)
docker-compose.yml      production compose (нужны секрет и приватная песочница)
.github/workflows/ci.yml  vet/staticcheck/govulncheck, тесты с -race, smoke
```

## Деплой

Общее для всех вариантов: коду нужна **песочница** — инстанс, принимающий `POST /compile` в формате Go Playground. В проде это должен быть ваш приватный инстанс (upstream: `github.com/golang/playground`; ему нужен sandbox-backend с gVisor/Docker), доступный только с сервера приложения. Дополнительно везде работает мониторинг через `/healthz` (liveness) и `/readyz` (готовность + состояние circuit breaker песочницы).

### Vercel (автоматически по push, zero-config)

Если проект на Vercel импортирован из этого GitHub-репозитория, деплой полностью автоматический: **каждый push в `main` пересобирает образ из `Dockerfile.vercel` и публикует его в production**, вручную ничего запускать не надо. Никаких переменных в дашборде для старта не требуется:

- секрет сессии генерируется при сборке образа — один на деплой, общий для всех инстансов этого деплоя (сессии переживают scale-to-zero), и ротируется при каждом новом деплое;
- публичный `play.golang.org` явно разрешён в образе (`GOST_ALLOW_PUBLIC_PLAYGROUND=true`) — код продолжит проверяться, но с квотами публичного сервиса.

Чтобы сделать Vercel-деплой строже, задайте в Project → Settings → Environment Variables (Production, а для превью — и Preview):

| Переменная | Эффект |
|---|---|
| `GOST_SESSION_SECRET` (≥32 символов) | стабильный секрет между деплоями (приоритетнее сгенерированного); активные тренировки не сбрасываются при редеплое |
| `GOST_PLAYGROUND_URL=https://ваша-песочница` | приватная песочница вместо публичной |

### Любой сервер: Docker Compose (рекомендуется)

Требования: Linux-сервер, Docker с Compose-плагином, домен и приватная песочница.

```bash
git clone https://github.com/GR1D4N/gost.git
cd gost

# Сгенерирует GOST_SESSION_SECRET в .env (600) и проверит GOST_PLAYGROUND_URL:
GOST_PLAYGROUND_URL=https://sandbox.internal.example.com ./deploy.sh
```

`deploy.sh` — это production-обёртка над `docker compose up -d --build`: разовый запуск или обновление одной командой. Вручную то же самое: положите в `.env` как минимум `GOST_SESSION_SECRET` (`openssl rand -hex 32`) и `GOST_PLAYGROUND_URL`, затем `docker compose up -d --build`.

Важные детали запуска:

- Контейнер слушает голый HTTP. Поставьте перед ним TLS-терминацию. Простейший вариант — Caddy на хосте (автоматический HTTPS), а порт приложения привяжите только к localhost: в `.env` добавьте `GOST_PORT=127.0.0.1:8787` и `GOST_TRUST_PROXY=true` (доверять `X-Forwarded-*` можно, только если порт приложения снаружи недоступен и единственным входом является ваш прокси).

  ```caddyfile
  gost.example.com {
      reverse_proxy 127.0.0.1:8787
      encode gzip
  }
  ```
- Без обратного прокси (порт опубликован наружу) оставьте `GOST_TRUST_PROXY=false` и терминируйте TLS средствами облака/балансировщика выше.
- Несколько реплик: задайте `GOST_REDIS_ADDR` — лимитеры станут общими. Семафоры параллелизма, список отзыва сессий и кеш остаются локальными на реплику (токены валидны на любой реплике при общем секрете, отзыв действует на реплике, принявшей close).

Проверка и обслуживание:

```bash
curl -fsS https://gost.example.com/healthz   # {"status":"ok","version":"2.2.0"}
curl -fsS https://gost.example.com/readyz    # готовность + executor circuit state
docker compose logs -f gost                  # structured-логи с X-Request-Id

# Обновление:
git pull && docker compose up -d --build

# Откат: тот же .env (секрет не менять!), код предыдущей версии:
git checkout <предыдущий коммит/тег> && docker compose up -d --build
```

Храните `.env` вне репозитория и делайте его бэкап: смена `GOST_SESSION_SECRET` инвалидирует все активные сессии и билеты заданий.

### Любой сервер: просто Docker

Образ собирается в два этапа: Go-тулчейн нужен только для сборки, в рантайме — `distroless/static` без shell и файловой системы на запись (задания и статика вшиты в бинарник). Секреты в общий образ не встраиваются: без `GOST_SESSION_SECRET` и приватного `GOST_PLAYGROUND_URL` контейнер в production-режиме завершится при старте с понятной ошибкой.

```bash
docker build -t gost:2.2.0 .
docker run -d --name gost --restart unless-stopped \
  --read-only --cap-drop ALL --security-opt no-new-privileges:true \
  --memory 256m --cpus 1.0 --pids-limit 128 \
  -p 127.0.0.1:8787:8787 \
  --env-file .env \
  gost:2.2.0
```

(`.env` здесь — обычный файл с переменными из таблицы настроек, как минимум с секретом и URL песочницы; дальше — тот же обратный прокси и `/healthz`.)

### Любой сервер: бинарник + systemd (без Docker)

Подойдёт, если песочница всё равно развёрнута отдельным сервисом.

```bash
go build -trimpath -buildvcs=false -o gost .
sudo useradd --system --no-create-home gost
sudo install -d -o gost -g gost /opt/gost
sudo install -o gost -g gost gost /opt/gost/gost
sudo install -d -m 750 /etc/gost
printf 'GOST_ENV=production\nGOST_ADDR=127.0.0.1:8787\nGOST_OPEN=false\nGOST_SESSION_SECRET=%s\nGOST_PLAYGROUND_URL=https://sandbox.internal.example.com\n' "$(openssl rand -hex 32)" | sudo tee /etc/gost/gost.env >/dev/null
sudo chmod 600 /etc/gost/gost.env
```

`/etc/systemd/system/gost.service`:

```ini
[Unit]
Description=gost — Go syntax trainer
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=gost
WorkingDirectory=/opt/gost
EnvironmentFile=/etc/gost/gost.env
ExecStart=/opt/gost/gost -addr 127.0.0.1:8787 -open=false
Restart=on-failure
RestartSec=2s
NoNewPrivileges=true
ProtectSystem=strict
PrivateTmp=true
ProtectHome=true

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now gost
sudo systemctl status gost        # логи: journalctl -u gost -f
```

Дальше — тот же обратный прокси на `127.0.0.1:8787` (Caddy — пример выше; для nginx: `proxy_pass http://127.0.0.1:8787;`), TLS и при необходимости `GOST_TRUST_PROXY=true` в env-файле. Обновление: пересобрать бинарник, заменить в `/opt/gost/gost`, `sudo systemctl restart gost`; откат — вернуть предыдущий бинарник и перезапустить.

### Если что-то не работает

| Симптом | Диагностика |
|---|---|
| Контейнер сразу завершается | `docker compose logs` / `journalctl -u gost`: в production стартует только с длинным `GOST_SESSION_SECRET` и приватным (или явно разрешённым) Playground |
| `502` от прокси | проверьте `/healthz` напрямую на `127.0.0.1:8787` и `GOST_ADDR`/`PORT` |
| Проверки отвечают `unavailable` | песочница недоступна или circuit breaker открыт: смотрите `/readyz` (`executor: open`) и логи; попытка студента не засчитывается |
| `429 сервер занят` | очередь переполнена: поднимите `GOST_MAX_CONCURRENT_CHECKS` пропорционально мощности песочницы или обождите минуту |
| После деплоя все сессии сброшены | ожидаемо при смене секрета: на Vercel секрет ротируется каждый деплой (зафиксируйте `GOST_SESSION_SECRET` в дашборде, чтобы не сбрасывал), на сервере — не меняйте секрет в `.env` |
