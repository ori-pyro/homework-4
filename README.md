# Разбор банковских SMS

Сервис принимает SMS о блокировке и разблокировке карт. Он возвращает тип операции и последние четыре цифры номера либо причину ручного разбора. Контракт описан в [OpenAPI](docs/openapi.yaml).

## Запуск

Нужен Go 1.22 или новее. Выполните команды из корня репозитория.

```powershell
go test ./...
go build ./...
go run .
```

Для переносимого Go в папке проекта можно вызвать `.\.go-local\go\bin\go.exe` вместо `go`.

| Переменная | Значение по умолчанию | Назначение |
|---|---|---|
| `HTTP_ADDR` | `127.0.0.1:8080` | Адрес сервера |
| `HTTP_TIMEOUT` | `10s` | Тайм-ауты чтения заголовков, чтения запроса и записи ответа |

## Запросы

Откройте второй терминал PowerShell, пока сервер запущен.

```powershell
$OutputEncoding = [System.Text.UTF8Encoding]::new($false)
'{"id":"sms-42","text":"Заблокируйте карту 1234"}' |
    curl.exe -i -X POST -H "Content-Type: application/json" --data-binary '@-' http://127.0.0.1:8080/sms/parse
```

Ответ `200 OK` содержит результат разбора.

```json
{"status":"parsed","operation":"block","last4":"1234"}
```

Если номера карты в SMS нет или найдено несколько вариантов, ответ `200 OK` содержит `status: manual_review` и причину в поле `reason`. Пустой текст, текст длиннее 1000 символов и некорректный JSON дают `400` с полем `error`. Размер тела HTTP-запроса ограничен 1 МиБ.

```powershell
'{"id":"sms-43","text":""}' |
    curl.exe -i -X POST -H "Content-Type: application/json" --data-binary '@-' http://127.0.0.1:8080/sms/parse
```

`GET /metrics` показывает число запросов разбора (`requests`), число ошибок (`errors`), число ручных разборов (`manual_reviews`) и суммарное время обработки (`total_duration_ms`) с момента запуска.

```powershell
curl.exe http://127.0.0.1:8080/metrics
```

Журнал содержит по одной JSON-строке на завершённый разбор с полями `id` и `status`.
