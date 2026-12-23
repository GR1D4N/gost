# Changelog

## 2.2.0 — типы заданий и раздел сложности

### Added

- Поддержка трёх типов разделов и заданий через `topic.json`:
  `code` (по умолчанию), `quiz` (варианты ответа, включая множественный
  выбор) и `text` (свободный ответ с нормализацией и проверкой формата).
- Раздел `complexity` («Сложность алгоритмов»): 30 text-заданий по Go-сниппетам,
  включая оценку временной сложности и дополнительной памяти.
- Вопросы `quiz` и `text` проверяются локально по подписанному билету, без
  обращения к Playground; правильные ответы и объяснения не отправляются
  клиенту до проверки.
- Подсветка синтаксиса Go в сниппетах заданий; блок кода растягивается на
  всю высоту, поле ответа прижато к низу.

### Changed

- `POST /api/check` принимает `code`, `selected` (для `quiz`) и `answer`
  (для `text`); для `quiz`/`text` возвращается `explanation` после верного ответа.
- Локальные проверки не занимают глобальный слот компилятора.
- Обновлены README и счётчики разделов/шаблонов (12 разделов, 159 шаблонов).

## 2.1.0 — production hardening

### Breaking changes

- Production (`GOST_ENV=production`) now **requires** a long session secret
  and a private `GOST_PLAYGROUND_URL` — with one exception: the Vercel image
  (`Dockerfile.vercel`) is zero-config for free hosting. It bakes a
  per-deployment secret at build time (shared by all instances of that
  deployment, rotated on redeploy; a dashboard `GOST_SESSION_SECRET`
  overrides it) and explicitly opts into the public playground
  (`GOST_ALLOW_PUBLIC_PLAYGROUND=true`). The generic `Dockerfile` bakes
  nothing and requires the env secret. Everywhere, the public
  `play.golang.org` is rejected at startup unless explicitly allowed.
  Local development (`go run .`) is unaffected.
- `POST /api/check` requires a signed per-task `ticket` returned by
  `GET /api/session`; forged or other-session tickets get `403`.
- Session tokens are no longer accepted from the `?sessionId=` query
  parameter (header only), and restoring a session by token alone
  (without matching `X-Gost-Client`) no longer works.
- `CheckResult`/`RunResult` gained a `status` field:
  `passed` | `failed` | `unavailable`. `ok` is kept for compatibility.

### Added

- `Executor` interface with a circuit breaker in front of the playground
  client: after repeated infrastructure failures requests fail fast as
  `unavailable` instead of holding semaphore slots for 40 s. Playground
  build/run timeouts under load are also reported as `unavailable`, not as
  a wrong answer, and never counted as a failed attempt by the frontend.
- Bounded queue for the global check semaphore (`GOST_CHECK_QUEUE_TIMEOUT`,
  default 5 s) instead of instant `429` on bursts, with `Retry-After`.
- Singleflight for identical concurrent checks and caching of deterministic
  compile errors (successes were already cached; test failures are not).
- Signed task tickets binding `topic+seed` to the issuing session.
- Real session revocation with per-generation tokens: `close` now actually
  invalidates the token family, while a fresh session for the same browser
  gets a new generation immediately.
- `/healthz` and `/readyz` (readyz reports executor breaker state),
  `X-Request-Id`, structured `slog` request logging, panic recovery logging
  with stack traces.
- Optional shared rate limiting across replicas via a stdlib-only RESP
  client (`GOST_REDIS_ADDR`); in-memory limiter stays the default.
- IPv6 addresses are aggregated to /64 for per-IP rate limits.
- Frontend: training progress and code drafts survive page reloads
  (localStorage snapshot), `unavailable` results are not counted as
  attempts, static assets are versioned, cached briefly and gzipped.
- CI: gofmt/vet/staticcheck/govulncheck, `go test -race`, Docker smoke test.
- Reference solutions for a representative task subset are now executed in
  tests against the real hidden test files locally.

### Fixed

- AST checks fail closed when the target function/struct is missing
  (node/methodCall/recursion/embedded previously passed silently).
- `methodCall` now recognises field receivers such as `c.mu.Lock()`.
- Package-level variable/const tasks no longer accept locals; `shortVar`
  no longer accepts declarations inside nested function literals.
- `call`/`builtin` checks ignore shadowing locals/non-builtins when
  `go/types` knows the object.
- Playground error line numbers are corrected for code submitted without
  a `package` clause.

### Security

- No secret material in the generic container image; startup validation
  fails fast on short/missing secrets in production. The Vercel image is
  the documented exception: its per-deployment build-time secret exists
  only inside that private deployment image.
- `GET /api/session` (task generation) is rate limited per session.
- Minimum Go version raised to 1.25; Docker builds use Go 1.26.
