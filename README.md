# 💻 Messenger-MCP

Мессенджер с поддержкой реального времени (WebSocket) и интеграцией с AI-агентами через протокол **Model Context Protocol (MCP)**.

## 🚀 О проекте

Проект представляет собой микросервисную архитектуру, состоящую из трех контейнеров:
1. **API Service (Go):** Основной сервер, обрабатывающий запросы от клиентов (REST API + WebSocket).
2. **MCP Server (Go):** Сервис-адаптер, который позволяет AI-агентам (например, DeepSeek Harness) подключаться к мессенджеру для чтения сообщений.
3. **Database (PostgreSQL):** Хранилище данных.

## 🏗 Архитектура (C4 Level 2)

Ниже представлена диаграмма контейнеров, показывающая, как сервисы взаимодействуют друг с другом.

![C4 Container Diagram](docs/c4_diagram.png)

**Как это работает:**
*   **Клиент** общается с API по HTTP (REST) и WebSocket (для real-time).
*   **API** сохраняет данные в PostgreSQL.
*   **MCP Server** выступает как «переводчик»: он ходит в API по HTTP, получает данные и отдает их AI-агенту по протоколу MCP (Streamable HTTP).

## 🗄 Схема базы данных

В проекте используются следующие таблицы:
* `users`: (id, username, password_hash, created_at) — пользователи.
* `chats`: (id, title, invite_code, created_at) — чаты.
* `chat_members`: (chat_id, user_id) — участники чатов.
* `messages`: (id, chat_id, sender_id, text, created_at) — сообщения.

## 🛠 Стек технологий

* **Язык:** Go (1.22+)
* **База данных:** PostgreSQL 16
* **Миграции:** golang-migrate (встроены в бинарник через `embed`)
* **Аутентификация:** JWT (golang-jwt), bcrypt для паролей
* **Real-time:** WebSocket (gorilla/websocket)
* **AI-интеграция:** Model Context Protocol (MCP) Go SDK
* **Контейнеризация:** Docker, Docker Compose
* **CI/CD:** GitHub Actions (тесты, линтер, сборка образа в GHCR)

## 🚦 Как запустить

1. Убедитесь, что у вас установлен Docker и Docker Compose.
2. Клонируйте репозиторий.
3. Создайте файл `.env` в корне проекта (пример есть в `.env.example`).
4. Выполните команду в корне проекта:
   ```bash
   docker-compose up --build -d
5. API будет доступно по адресу http://localhost:8080.
6. MCP-сервер будет доступен по адресу http://localhost:9090/mcp.

## 🧪 Тестирование API
Пример запроса на создание пользователя:
   ```http
   POST /register
   {
   "username": "timur",
   "password": "qwerty1234"
   }
   ```

Пример запроса на вход:

   ```http
   POST /login
   {
   "username":"timur",
   "password":"qwerty1234"
   }
   ```

Пример запроса на создание чата:

   ```http
   POST /chats/createchat
   {
   "title":"MyChat",
   }
   ```

Пример запроса на создание сообщения:

   ```http
   POST /chats/4/messages
   Authorization: Bearer <ваш_JWT_токен>
   {
     "text": "Привет из HTTP!"
   }
   ```

## 🤖 Подключение к AI-агенту (MCP)
Установите плагин dsh-mcp-center в DeepSeek Harness.

В настройках плагина добавьте MCP-сервер:

Type: Streamable HTTP

URL: http://localhost:9090/mcp

Auth: None

В новой сессии попросите агента: "Используй login_user, а потом read_messages для чата (id вашего чата)".

## 📌 Известные ограничения (MVP)
Тестирование: Покрыты только базовые тесты (go test -race). Полное покрытие запланировано на следующую итерацию.

MCP: Реализованы только инструменты login_user и read_messages (чтение).

WebSocket: Реализован Hub-паттерн, но без поддержки переподключения с сохранением истории.

## 👤 Автор
[Тимур Фаттахов] — GitHub