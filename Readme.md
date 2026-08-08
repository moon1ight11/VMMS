# Vehicle Maintenance Management System (VMMS)
Backend-система для управления техническим обслуживанием автомобилей с микросервисной архитектурой, асинхронными уведомлениями и распределённой трассировкой.


## Оглавление
- [Возможности](#возможности)
- [Технологический стек](#технологический-стек)
- [Архитектура](#архитектура)
- [Микросервисы](#микросервисы)
  - [API Gateway](#1-api-gateway)
  - [Car Service](#2-car-service)
  - [Notification Service](#3-notification-service)
- [Быстрый старт](#быстрый-старт)
- [API Документация](#api-документация)
- [Особенности реализации](#особенности-реализации)
  - [Аутентификация и авторизация](#аутентификация-и-авторизация)
  - [Паттерн Outbox](#паттерн-outbox)
  - [Трассировка](#трассировка)
  - [Логирование](#логирование)
  - [Graceful Shutdown](#graceful-shutdown)
  - [Миграции базы данных](#миграции-базы-данных)
  - [Транзакции и целостность данных](#транзакции-и-целостность-данных)
  - [Безопасность](#безопасность)
- [Мониторинг](#мониторинг)
- [Контейнеризация](#контейнеризация)
- [Планы по развитию](#планы-по-развитию)


## Возможности
- **Аутентификация** — JWT-токены в HttpOnly cookies с настраиваемым временем жизни
- **Управление пользователями** — регистрация, вход, выход, получение профиля
- **Управление автомобилями** — добавление, просмотр списка, получение по ID
- **Замена масла** — фиксация замены с обновлением пробега, валидация нового пробега
- **Уведомления** — асинхронная генерация и доставка уведомлений о событиях
- **Микросервисная архитектура** — три независимых сервиса: API Gateway, Car Service, Notification Service
- **Гарантированная доставка событий** — паттерн Outbox с фоновым воркером и повторными попытками
- **Распределённая трассировка** — сквозная передача контекста между всеми сервисами (OpenTelemetry + Jaeger)
- **Валидация** — проверка входных данных на всех уровнях (email, пароль, параметры автомобиля)
- **Чистая архитектура** — разделение на слои (handler/usecase/repository/domain) с интерфейсами
- **Юнит-тесты** — покрытие бизнес-логики тестами (24 теста)
- **Graceful Shutdown** — корректное завершение с ожиданием активных запросов и закрытием соединений
- **Миграции** — автоматическое применение миграций при старте сервисов
- **Логирование** — структурированное логирование с ротацией файлов во всех сервисах


## Технологический стек
- **Основной язык** — Go 1.21+
- **API Gateway** — GraphQL (gqlgen), HTTP-сервер
- **Межсервисное взаимодействие** — gRPC (API Gateway → Car Service), HTTP (Car Service → Notification Service)
- **Базы данных** — MySQL (две независимые БД)
- **Аутентификация** — JWT (access token в HttpOnly cookie)
- **Хэширование паролей** — bcrypt
- **Конфигурация** — Viper (YAML + env)
- **Трассировка** — OpenTelemetry (OTLP), Jaeger
- **Логирование** — Slog + lumberjack (ротация логов)
- **Миграции** — goose
- **Protobuf** — Protocol Buffers для gRPC-контрактов
- **Тестирование** — стандартный testing, table-driven tests
- **Контейнеризация** — Docker, Docker Compose
- **Архитектура** — Clean Architecture


## Архитектура
Проект построен на принципах **Clean Architecture** и состоит из трёх независимых микросервисов, каждый со своим разделением на слои:

- **Handler / Delivery** — GraphQL-резолверы (API Gateway), gRPC-хендлеры (Car Service), HTTP-обработчики (Notification Service)
- **Service / Usecase** — бизнес-логика приложения
- **Repository** — слой доступа к данным (MySQL, gRPC-клиент, HTTP-клиент, файловое хранилище)
- **Domain** — модели и интерфейсы, не зависящие от внешних фреймворков

### Схема взаимодействия

```mermaid
graph TB
    Client[Client]
    Gateway[API Gateway<br/>GraphQL + JWT]
    Jaeger[Jaeger]
    CarDB[(MySQL<br/>vmms_carservice)]
    GatewayDB[(MySQL<br/>vmms_gateway)]
    CarService[Car Service<br/>gRPC + Outbox]
    NotificService[Notification Service<br/>HTTP]

    Client -->|GraphQL| Gateway
    Gateway -->|JWT verify| GatewayDB
    Gateway -->|gRPC| CarService
    CarService -->|SQL| CarDB
    CarService -->|HTTP| NotificService
    Gateway -.->|OTLP| Jaeger
    CarService -.->|OTLP| Jaeger
    NotificService -.->|OTLP| Jaeger

    subgraph Car Service internal
        CarHandler[gRPC Handler] --> CarUsecase[Car Usecase]
        CarUsecase --> CarsRepo[(Cars Repo)]
        CarUsecase --> OutboxRepo[(Outbox Repo)]
        OutboxWorker[Outbox Worker] --> OutboxRepo
        OutboxWorker --> NotificClient[HTTP Client]
    end
```

### Взаимодействие между сервисами
1. Клиент отправляет GraphQL-запрос в `API Gateway`
2. `Gateway` проверяет `JWT`, извлекает `userId` и `email` из контекста
3. Для операций с автомобилями `Gateway` вызывает `Car Service` по `gRPC`, контекст трассировки передаётся автоматически через `otelgrpc`
4. `Car Service` выполняет операцию в `MySQL`, записывает событие в `outbox` (статус `pending`) в рамках одной транзакции
5. Фоновый `Outbox Worker` раз в 5 секунд забирает сообщения (`pending`/`failed`), отправляет в `Notification Service`, обновляет статус на `sent` или `failed`
6. `Notification Service` формирует уведомление и сохраняет в текстовый файл


## Микросервисы
### 1. API Gateway
- **Назначение:** единая точка входа, GraphQL-сервер, управление пользователями и аутентификация
- **Порт:** 8080
- **База данных:** MySQL `vmms_gateway` (таблица `users`)
- **Протокол взаимодействия с Car Service:** gRPC-клиент с автоматической трассировкой и retry

**GraphQL-эндпоинты:**
| Тип | Эндпоинт | Назначение |
|-----|----------|------------|
| Query | `me` | Данные текущего пользователя |
| Query | `myCars` | Список автомобилей пользователя |
| Query | `myCar(id)` | Детальная информация об авто |
| Mutation | `register` | Регистрация нового пользователя |
| Mutation | `login` | Вход в систему |
| Mutation | `logout` | Выход из системы |
| Mutation | `carRegister` | Добавление автомобиля |
| Mutation | `oilChange` | Фиксация замены масла |

**Слои сервиса:**
- **Delivery:** GraphQL-резолверы (gqlgen), middleware (CORS, Tracing, Auth, ResponseWriter)
- **Usecase:** `UserUsecase` (регистрация, логин, валидация), `AutoUsecase` (проксирование в Car Service через интерфейс `AutoRepository`)
- **Repository:** `UserRepo` (MySQL, пользователи), `GRPCClient` (gRPC-клиент, реализует `AutoRepository`)

### 2. Car Service
- **Назначение:** хранение и управление автомобилями, бизнес-логика замены масла, генерация событий через паттерн Outbox
- **Порт:** 50053 (gRPC)
- **База данных:** MySQL `vmms_carservice` (таблицы `cars`, `outbox_messages`)
- **Протокол взаимодействия с Notification Service:** HTTP-клиент с трассировкой

**gRPC-методы (AutoService):**
| Метод | Назначение |
|-------|------------|
| `AddCar` | Добавление автомобиля с валидацией полей |
| `OilChange` | Обновление пробега с проверкой, что новый больше текущего |
| `GetUsersCars` | Список автомобилей с сортировкой по остатку до замены масла |
| `GetOneCar` | Детальная информация с проверкой принадлежности пользователю |

**Слои сервиса:**
- **Delivery:** `CarGrpcServer` — gRPC-хендлеры, трассировка через `otelgrpc.NewServerHandler()`
- **Usecase:** `AutoUsecase` — бизнес-логика (валидация, транзакции, outbox), зависит от интерфейсов `CarsRepository`, `OutboxRepository`
- **Repository:** `CarsRepo` (MySQL), `OutboxRepo` (MySQL, статусы: `pending`/`sent`/`failed`), `NotificationClient` (HTTP-клиент)

**Фоновые процессы:**
- **Outbox Worker** — горутина с интервалом 5 секунд, обрабатывает сообщения `pending` и `failed`, отправляет в Notification Service, обновляет статус

### 3. Notification Service
- **Назначение:** приём событий от Car Service, формирование и сохранение уведомлений
- **Порт:** 8085 (HTTP)
- **Хранилище:** файлы `notifications_YYYY-MM-DD.txt` в директории `./notifications/`
- **Трассировка:** OpenTelemetry с пробросом контекста через HTTP-заголовки

**HTTP-эндпоинты:**
| Метод | Путь | Назначение |
|-------|------|------------|
| `POST` | `/notifications` | Приём события, формирование уведомления, сохранение в файл |

**Типы уведомлений:**
| Событие | Тип | Содержание |
|---------|-----|------------|
| `car_added` | Регистрация авто | Модель, год выпуска |
| `oil_changed` | Замена масла | Рекомендация: пробег +7000 км или дата +6 месяцев |

**Слои сервиса:**
- **Delivery:** HTTP-хендлер с проверкой метода и трассировкой
- **Usecase:** `Notificservice` — формирование уведомлений (CarRegistered, OilChange)
- **Repository:** `NotificationRepo` — потокобезопасная запись в файлы с мьютексом


## Быстрый старт
### Предварительные требования
- Go 1.21+
- Docker и Docker Compose

### Локальный запуск
1. **Клонировать репозиторий**
2. **Настроить конфигурацию**
   - Создать `config.yaml` в корне каждого сервиса на основе приложенных примеров
   - Указать параметры подключения к БД, секретный ключ JWT, порты
3. **Запустить инфраструктуру**
   - В директориях `api-gateway` и `car-service` выполнить `docker-compose up -d`
4. **Запустить сервисы**
   - API Gateway: `go run main.go` 
   - Car Service: `go run main.go` 
   - Notification Service: `go run main.go` 


## API Документация
### GraphQL (API Gateway)
Основной интерфейс взаимодействия с системой — `GraphQL API`
**Эндпоинты:**
- `/query` — выполнение GraphQL-запросов и мутаций
- `/playground` — интерактивная среда разработки GraphQL
**Мутации:**
- `register(email: String!, password: String!, name: String!): AuthPayload` — регистрация нового пользователя
- `login(email: String!, password: String!): AuthPayload` — вход в систему
- `logout: Boolean` — выход из системы (удаление токена из cookie)
- `carRegister(brand: String!, model: String!, year: Int!, mileage: Int!, lastOilChangeMileage: Int!): Car` — добавление автомобиля
- `oilChange(carId: String!, mileage: Int!): Car` — фиксация замены масла
**Запросы:**
- `me: User` — данные текущего пользователя
- `myCars: [Car]` — список автомобилей пользователя
- `myCar(carId: String!): Car` — детальная информация об автомобиле

### gRPC (Car Service)
Внутренний протокол взаимодействия между API Gateway и Car Service.
**Сервис AutoService:**
- `AddCar(AddCarRequest) returns (CarResponse)` — добавление автомобиля
- `OilChange(OilChangeRequest) returns (CarResponse)` — замена масла
- `GetUsersCars(GetUsersCarsRequest) returns (GetUsersCarsResponse)` — список авто пользователя
- `GetOneCar(GetOneCarRequest) returns (CarResponse)` — одно авто по ID

### HTTP (Notification Service)
Внутренний протокол взаимодействия между Car Service и Notification Service.
**Эндпоинт:**
- `POST /notifications` — прием события в формате JSON


## Особенности реализации
### Аутентификация и авторизация
- Access-токен хранится в HttpOnly cookie с настраиваемым именем и временем жизни
- При регистрации и входе JWT генерируется (HS256), подписывается секретным ключом и устанавливается в cookie
- При выходе cookie очищается
- `AuthMiddleware` извлекает токен из cookie, верифицирует, помещает `userId` и `email` в контекст запроса
- Защищённые резолверы проверяют наличие `userId` через `RequireAuth`
- Пароли хэшируются bcrypt
- Настройка `Secure` cookie через конфиг (`jwt.secure_cookie`)

### Паттерн Outbox
- Все мутации в Car Service выполняются в одной транзакции: операция с автомобилем + запись события в `outbox_messages`
- Статусы сообщений: `pending` (новое), `sent` (отправлено), `failed` (ошибка)
- Новые сообщения создаются со статусом `pending`
- `Outbox Worker` каждые 5 секунд забирает сообщения `pending` и `failed`, отправляет в Notification Service
- При успехе — `sent`, при ошибке — `failed` (повтор в следующем цикле)
- Блокировка строк через `FOR UPDATE` для консистентности

### Трассировка
- OpenTelemetry с экспортом в Jaeger через OTLP/gRPC
- Все три сервиса имеют TracerProvider с настраиваемым семплированием
- gRPC: контекст передаётся автоматически через `otelgrpc` (server + client handler)
- HTTP: контекст передаётся через заголовки (TracingMiddleware)
- Спаны на всех слоях: HTTP, GraphQL, gRPC, Usecase, Repository
- `X-Trace-Id` в заголовках ответа API Gateway

### Логирование
- Структурированное логирование через Slog (уровни DEBUG, INFO, WARN, ERROR)
- Ротация файлов через lumberjack с настраиваемым размером
- Атрибут `service` добавляется через `slog.With` при создании логгера
- Единый стиль ошибок: `слой.Сущность.Метод: %w`

### Graceful Shutdown
При получении SIGINT или SIGTERM каждый сервис:
1. Логирует получение сигнала
2. Прекращает приём новых соединений
3. Ожидает завершения активных запросов (таймаут 30 секунд)
4. Корректно закрывает gRPC-сервер, HTTP-сервер, TracerProvider
5. Останавливает фоновые горутины (Outbox Worker в Car Service)
6. Закрывает соединения с БД

### Миграции базы данных
- Автоматическое применение миграций при старте через goose
- API Gateway: БД `vmms_gateway`, таблица `users`
- Car Service: БД `vmms_carservice`, таблицы `cars`, `outbox_messages`
- Индексы: `users` (email, created_at), `cars` (user_id, created_at), `outbox_messages` (status, created_at)

### Транзакции и целостность данных
- `AddCar` и `OilChange` выполняются в транзакциях (Read Committed)
- Запись в `cars` + запись в `outbox_messages` атомарны
- Проверка принадлежности автомобиля пользователю во всех операциях
- Валидация: новый пробег не может быть меньше текущего

### Безопасность
- Пароли хэшируются bcrypt
- JWT подписывается HS256, секретный ключ в конфигурации
- Токен в HttpOnly cookie (недоступен из JavaScript)
- Валидация: email (формат, длина), пароль (6-72 символов), имя (2-100 символов)
- CORS настроен для доверенного источника
- gRPC-вызовы с таймаутом
- Secure cookie через конфиг

## Мониторинг
Распределённая трассировка на базе Jaeger (OpenTelemetry):
- API Gateway: Jaeger UI на порту 16686
- Car Service: Jaeger UI на порту 16687
- Трассируются все слои: HTTP, GraphQL, gRPC, SQL, Usecase, Repository
- Семплирование настраивается для каждого сервиса

## Контейнеризация
Docker Compose для каждого сервиса:
- **API Gateway:** MySQL, Jaeger
- **Car Service:** MySQL, Jaeger
- **Notification Service:** запускается локально

Базы данных с healthcheck (интервал 10 секунд), автоматический перезапуск.

## Планы по развитию
- [ ] Refresh-токены для повышенной безопасности
- [ ] Отправка уведомлений по email/SMS
- [ ] Плановое ТО — отслеживание нескольких типов обслуживания (масло, фильтры, тормоза, ГРМ)
- [ ] История обслуживания — журнал всех операций по каждому автомобилю
- [ ] Загрузка документов (чеки, сервисные книжки)
- [ ] Статистика расходов на обслуживание по периодам