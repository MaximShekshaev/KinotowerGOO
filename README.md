# Kinotower Go API

REST API сервер для кинотеатра на Go с использованием PostgreSQL.

## Технологии

- Go 1.26.1
- PostgreSQL
- JWT для аутентификации
- Chi Router
- pgx драйвер

## Запуск

1. Установите зависимости:
```bash
go mod tidy
```

2. Настройте базу данных PostgreSQL и переменные окружения в `.env`:
```
POSTGRES_USER=postgres
POSTGRES_PASSWORD=123456
POSTGRES_DB=kinotower
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
```

3. Запустите миграции:
```bash
# Используйте docker-compose или вручную
docker-compose up -d
```

4. Соберите и запустите сервер:
```bash
go build ./cmd/server
./server
```

## API Endpoints

### Публичные эндпоинты

#### Аутентификация
- `POST /api/v1/auth/signup` - Регистрация пользователя
- `POST /api/v1/auth/signin` - Вход в систему

#### Фильмы
- `GET /api/v1/films` - Получить список фильмов с фильтрацией, сортировкой и пагинацией
  - Query параметры: `page`, `size`, `category_id`, `country_id`, `search`, `sort_by`, `sort_order`
- `GET /api/v1/films/{id}` - Получить фильм по ID
- `GET /api/v1/films/{id}/reviews` - Получить отзывы к фильму

#### Категории и страны
- `GET /api/v1/categories` - Получить все категории
- `GET /api/v1/countries` - Получить все страны
- `GET /api/v1/genders` - Получить все гендеры

### Защищенные эндпоинты (требуют Bearer токен)

#### Пользователи
- `GET /api/v1/users/{userID}` - Получить профиль пользователя
- `PUT /api/v1/users` - Обновить профиль пользователя
- `DELETE /api/v1/users` - Удалить аккаунт пользователя

#### Отзывы
- `POST /api/v1/users/{userID}/reviews` - Создать отзыв
- `GET /api/v1/users/{userID}/reviews` - Получить отзывы пользователя
- `DELETE /api/v1/users/{userID}/reviews/{reviewID}` - Удалить отзыв

#### Рейтинги
- `POST /api/v1/users/{userID}/ratings` - Поставить оценку фильму
- `GET /api/v1/users/{userID}/ratings` - Получить оценки пользователя
- `DELETE /api/v1/users/{userID}/ratings/{ratingID}` - Удалить оценку

## Фильтрация и сортировка

### GET /api/v1/films

- `page` (int, default: 1) - Номер страницы
- `size` (int, default: 10, max: 100) - Размер страницы
- `category_id` (int) - Фильтр по категории
- `country_id` (int) - Фильтр по стране
- `search` (string) - Поиск по названию фильма
- `sort_by` (string) - Сортировка: `name`, `year`, `rating`
- `sort_order` (string) - Порядок: `asc`, `desc`

## Аутентификация

Используйте Bearer токен в заголовке `Authorization`:

```
Authorization: Bearer <your-jwt-token>
```

## Форматы данных

- Время: ISO-8601 (2006-01-02T15:04:05Z07:00)
- Content-Type: application/json
- HTTP статус-коды: стандартные REST API коды

## Структура проекта

```
internal/
├── core/
│   ├── router/     # Маршрутизация
│   └── server/     # HTTP сервер
├── dto/            # Data Transfer Objects
├── handler/        # HTTP обработчики
├── middleware/     # Промежуточное ПО
├── models/         # Модели данных
├── repository/     # Репозиторий (данные)
└── service/        # Бизнес-логика
```

## База данных

Схема включает таблицы:
- users (пользователи)
- films (фильмы)
- categories (категории)
- countries (страны)
- genders (гендеры)
- reviews (отзывы)
- ratings (оценки)
- categories_films (связь фильмов и категорий)