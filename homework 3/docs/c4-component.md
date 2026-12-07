# Компоненты API Service

```mermaid
C4Component
    Container_Boundary(api, "API Service") {
        Boundary(entry, "Вход") {
            Component(controller, "REST-контроллер", "Go")
        }
        Boundary(logic, "Бизнес-логика") {
            Component(usecase, "Разбор SMS", "Use Case")
            Component(readOps, "Чтение логов и метрик", "Use Case")
        }
        Boundary(adapters, "Адаптеры") {
            Component(parser, "Парсер", "Go")
            Component(logger, "Log Storage", "Go")
            Component(metrics, "Метрики", "Go")
        }
    }

    Rel(controller, usecase, "POST /sms/parse")
    Rel(usecase, parser, "1")
    Rel(usecase, logger, "2")
    Rel(controller, readOps, "GET /logs или GET /metrics")
    Rel(readOps, logger, "3")
    Rel(readOps, metrics, "4")
    UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="2")
```

1. Через порт парсера сценарий получает результат распознавания операции и полного номера карты.
2. Сценарий передаёт в Log Storage ID сообщения и статус разбора. HTTP-слой фиксирует время события, код ответа и длительность обработки.
3. Для `GET /logs` сценарий запрашивает запись из Log Storage по ID.
4. Для `GET /metrics` сценарий запрашивает показатели, рассчитанные по логам.
