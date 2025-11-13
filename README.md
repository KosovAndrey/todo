# To-Do List API (Go/Gin)

[![Go Version](https://img.shields.io/badge/Go-1.24.3-blue.svg)](#tech-stack)
[![Gin-Gonic](https://img.shields.io/badge/Framework-Gin-0080FF.svg)](#tech-stack)
[![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL-336791.svg)](#tech-stack)
[![Swagger](https://img.shields.io/badge/Docs-Swagger-85EA2D.svg)](#documentation)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](https://opensource.org/licenses/MIT)

Бэкенд-сервис для управления To-Do задачами, написанный на Go. Проект реализован с использованием **Clean Architecture** (Handler → Service → Repository) и предоставляет защищенный RESTful API для регистрации пользователей и управления задачами.

## Статус и технологии

- **Язык:** Go 1.24.3
- **Фреймворк:** Gin-Gonic (HTTP)
- **База данных:** PostgreSQL
- **ORM/БД:** sqlx
- **Конфигурация:** Viper
- **Логирование:** Logrus
- **Хеширование паролей:** bcrypt
- **Тестирование:** Testify, Gomock
- **Контейнеризация:** Docker, Docker Compose

## Ключевые особенности

- **CRUD для списков и задач**: Полный набор операций.
- **Аутентификация JWT**: Защита всех эндпоинтов.
- **Безопасные пароли**: Хеширование паролей с использованием bcrypt.
- **Тестирование**: Unit-тесты через Testify с мокаемыми зависимостями через Gomock.
- **Конфигурация через Viper**: Настройки можно задавать через `config.yaml` или переменные окружения.
- **Docker-ready**: Готовые `Dockerfile` и `docker-compose.yaml`.

## Запуск проекта

### 1. Требования
- Go 1.24.3+
- Docker и Docker Compose

### 2. Локальный запуск (Docker Compose)

Рекомендуется запуск через Docker Compose — это автоматически поднимет базу данных и сервис.

```bash
# Сборка приложения и Docker-образа
make build

# Применение миграций к базе данных (обязательно при первом запуске)
make migrate

# Запуск приложения и PostgreSQL
make run
```

Сервис будет доступен на http://localhost:8000


##  Тестирование

### Запуск тестов

```bash
# Запуск всех unit-тестов
go test ./...

# Запуск тестов с отображением покрытия
go test -v -cover ./...

```

## Документация API (Swagger)

API документирован с использованием Swagger (OpenAPI). Документация генерируется автоматически на основе комментариев в коде Go.

### Генерация документации

Если вы внесли изменения в эндпоинты, обновите документацию (требуется установленный `swag`):

```bash
swag init
```

### Доступ к документации

После запуска сервиса Swagger-документация будет доступна по адресу:
http://localhost:8000/swagger/index.html

## Лицензия

Проект лицензирован под **MIT License**.