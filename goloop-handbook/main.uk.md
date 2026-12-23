# GoLoop One - книга рецептів для Go API

📖 [English](main.md) · **Українська**

*Одне рішення для Go API, задача за задачею.*

Вітаємо. Ця книга допоможе вам збудувати Go API за допомогою GoLoop, починаючи з
того, що вам справді треба зробити: прочитати конфігурацію, віддати JSON по HTTP,
почистити форму реєстрації, зберегти рядки в PostgreSQL, запитати мовну модель.
На кожну задачу ви отримуєте рецепт, який можна прочитати, запустити й
пристосувати.

Кожен рецепт - це повноцінна програма в теці [`recipes/`](recipes/), зі своїм
`go.mod`, `main.go` і `main_test.go`. Глава показує реальний вивід її запуску,
тож ви бачите саме те, що код робить.

## Як користуватися книгою

- Читайте главу заради ідеї; відкривайте теку рецепта заради цілої програми.
- Щоб запустити рецепт самостійно:

  ```sh
  cd recipes/<назва>
  go test ./...
  go run .
  ```

- Глави впорядковані, але незалежні. Частина I бере по одному модулю за раз;
  подальші частини поєднують їх у сервіс.
- Ви берете один рецепт, не беручи решту: кожен модуль GoLoop - окремий
  [stdlib-first](../README.UK.md) пакет зі своєю версією.

## Зміст

### Частина I - по одному модулю за раз

- [01. Конфігурація, якою можна керувати](chapters/01-configuration.uk.md) -
  `env`, `opt`, `yaml` · рецепт [`001-configuration`](recipes/001-configuration/)
- [02. JSON HTTP API без фреймворка](chapters/02-http-json-api.uk.md) -
  `mux`, `resp`, `middlewares` · рецепт [`002-http-json-api`](recipes/002-http-json-api/)
  · [Запит до стрічки через `netguard`](chapters/02-http-json-api.uk.md#запит-до-url-користувача)
- [03. Валідація й чистка вводу](chapters/03-validate-and-clean.uk.md) -
  `is`, `norm` · рецепт [`003-validate-and-clean`](recipes/003-validate-and-clean/)

### Частина II - дані й моделі

- [04. Типобезпечний PostgreSQL з міграціями](chapters/04-postgresql.uk.md) -
  `pgc` · рецепт [`004-postgresql`](recipes/004-postgresql/)
  · [Застосування `pgerr` і `seal` у запитах](chapters/04-postgresql.uk.md#помилки-обмежень-та-зашифровані-поля)
- [05. Запитати мовну модель, змінити провайдера](chapters/05-ai.uk.md) -
  `ai`, `anthropic`, `openai` · рецепт [`005-ai`](recipes/005-ai/)
- [06. Сесії, токени й паролі](chapters/06-auth.uk.md) - `auth`, `jwt`,
  `session`, `key` · рецепт [`006-auth`](recipes/006-auth/)
- [07. Слаги, транслітерація й регістри](chapters/07-slug.uk.md) - `slug`, `t13n`,
  `scs` · рецепт [`007-slug`](recipes/007-slug/)

### Частина III - увесь стек

- [08. Життєвий цикл сервісу](chapters/08-lifecycle.uk.md) - `app`, `observe`, `log`
  · рецепт [`008-lifecycle`](recipes/008-lifecycle/)
- [09. Реальний час на WebSocket](chapters/09-websocket.uk.md) - `websocket`
  · рецепт [`009-websocket`](recipes/009-websocket/)
- [10. Складаємо все разом](chapters/10-whole-stack.uk.md) - один API на цілому
  стеку GoLoop · рецепт [`010-whole-stack`](recipes/010-whole-stack/)

### Частина IV - Патерни з бойових проєктів

Ці приклади взято із сервісів, що працюють на GoLoop у продакшні. Вони
спираються на рецепти з частин I–III.

- [11. Вхід, який переживе продакшн](chapters/11-hardened-signin.uk.md) -
  `env`, `jwt`, `argon2id`, `auth`, `middlewares`, `mux`, `resp`
  · рецепт [`011-hardened-signin`](recipes/011-hardened-signin/)
- [12. Життєвий цикл refresh-токена](chapters/12-refresh-lifecycle.uk.md) - `auth`,
  `auth/authtest` · рецепт [`012-refresh-lifecycle`](recipes/012-refresh-lifecycle/)
- [13. За зворотним проксі](chapters/13-reverse-proxy.uk.md) - `middlewares`
  (RealIP, RateLimit, контекст-логер) · рецепт [`013-reverse-proxy`](recipes/013-reverse-proxy/)
  · [Визначення країни за допомогою `mmdb`](chapters/13-reverse-proxy.uk.md#визначення-країни)
- [14. AI у продакшн-формі](chapters/14-ai-production.uk.md) - `ai`, `anthropic`,
  `openai` · рецепт [`014-ai-production`](recipes/014-ai-production/)
- [15. Помилки, на які фронтенд робить switch](chapters/15-error-slugs.uk.md) - `resp`,
  `qp`, `mux` · рецепт [`015-error-slugs`](recipes/015-error-slugs/)
- [16. Каталог, який ведуть руками](chapters/16-yaml-catalog.uk.md) - `yaml`
  · рецепт [`016-yaml-catalog`](recipes/016-yaml-catalog/)

### Частина V - Пошта

- [17. Приймання пошти з перевіркою відправника](chapters/17-mail-gateway.uk.md) -
  `smtp`, `mailauth`, `message`, `mail` · рецепт [`017-mail-gateway`](recipes/017-mail-gateway/)

## Почніть звідси

Уперше з GoLoop? Почніть із [передмови](chapters/00-preface.uk.md), далі читайте
Частину I по порядку. Уже знаєте, що вам треба? Переходьте одразу до потрібної
глави.

---

*GoLoop - це група малих сфокусованих Go-модулів. Повний список модулів і
принципи дизайну - у [README проєкту](../README.UK.md).*
