# Контейнеры сервиса разбора SMS

```mermaid
C4Container
    Boundary(client, "Клиент") {
        System_Ext(channel, "SMS-канал банка", "Отправляет SMS на разбор")
    }
    System_Boundary(service, "Сервис разбора SMS") {
        Container(api, "API Service", "", "Принимает SMS и передаёт его парсеру")
        ContainerDb(logs, "Log Storage", "Локальный файл", "Хранит логи обработки SMS")
    }
    Boundary(ops, "Логи и мониторинг") {
        System_Ext(monitoring, "Мониторинг", "Показывает нагрузку, ошибки, задержки и долю ручного разбора")
    }

    Rel(channel, api, "1 — HTTP/JSON")
    Rel(api, logs, "3 — файловая система")
    Rel(monitoring, api, "2 — HTTP/JSON")
    UpdateLayoutConfig($c4ShapeInRow="2", $c4BoundaryInRow="1")
```

1. ID и текст SMS в `POST /sms/parse`.
2. Мониторинг читает запись из Log Storage по ID через `GET /logs` и получает показатели по логам через `GET /metrics`.
3. API Service записывает в файл Log Storage время события, код HTTP-ответа и длительность обработки, а при наличии — ID сообщения и статус разбора.

