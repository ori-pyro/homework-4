# Разбор банковских SMS

Сервис принимает SMS о блокировке и разблокировке карт. Он возвращает тип операции и последние четыре цифры номера либо причину ручного разбора. Контракт описан в [OpenAPI](openapi.yaml).

## Структура проекта

| Папка | Ответственность |
|---|---|
| `domain/` | Тип результата разбора и интерфейсы ядра |
| `application/` | Разбор SMS в `POST_parse_sms.go`, чтение журнала в `GET_logs.go`, чтение метрик в `GET_metrics.go` |
| `adapters/` | Приём HTTP-запросов, парсер SMS в `outbound/parser.go`, локальный журнал и расчёт метрик |
| `infrastructure/` | Чтение настроек, подключение компонентов и запуск HTTPS-сервера |
| `tests/` | Юнит-тесты в `unit_test.go`, интеграционные тесты в `integration_test.go` |

## Запуск

Нужен Go 1.22 или новее. Выполните команды из корня репозитория.

```powershell
go test ./...
go build ./...
```

Для переносимого Go в папке проекта можно вызвать `.\.go-local\go\bin\go.exe` вместо `go`.

Для первого запуска создайте локальный сертификат командой `.\infrastructure\scripts\dev-cert.ps1`. Сертификат и ключ появятся в `.local/`. Если файлы уже созданы, используйте их.

Из корня проекта запустите программу одной командой.

```powershell
go run ./infrastructure
```

Сервер запускается на `https://127.0.0.1:8080`. Остановить его можно через `Ctrl+C`.

Сервер читает настройки при запуске из [infrastructure/config.json](infrastructure/config.json). Относительные пути указаны от корня проекта.

| Поле | Исходное значение | Назначение |
|---|---|---|
| `http_addr` | `127.0.0.1:8080` | Адрес сервера |
| `http_timeout` | `10s` | Тайм-ауты чтения заголовков, чтения запроса и записи ответа |
| `tls_cert_file`, `tls_key_file` | `.local/cert.pem`, `.local/key.pem` | Сертификат и ключ HTTPS-сервера |
| `log_file` | `adapters/outbound/log_storage.log` | Файл журнала |

## Запросы

Отправьте запрос из отдельного терминала PowerShell.

```powershell
$OutputEncoding = [System.Text.UTF8Encoding]::new($false)
'{"id":"sms-42","text":"Заблокируйте карту 1234"}' |
    curl.exe --cacert .local/cert.pem -i -X POST -H "Content-Type: application/json" --data-binary '@-' https://127.0.0.1:8080/sms/parse
```

Ответ `200 OK` содержит результат разбора.

```json
{"status":"parsed","operation":"block","last4":"1234"}
```

Если номера карты в SMS нет или найдено несколько вариантов, ответ `200 OK` содержит `status: manual_review` и причину в поле `reason`. Пустой текст, текст длиннее 1000 символов и некорректный JSON дают `400` с полем `error`. Размер тела HTTP-запроса ограничен 1 МиБ.

```powershell
'{"id":"sms-43","text":""}' |
    curl.exe --cacert .local/cert.pem -i -X POST -H "Content-Type: application/json" --data-binary '@-' https://127.0.0.1:8080/sms/parse
```

## Журнал и метрики

`GET /logs?id=sms-42` возвращает последний сохранённый статус разбора для указанного ID. Без ID сервер вернёт `400`. Если для ID ещё нет статуса, сервер вернёт `404`.

```powershell
curl.exe --cacert .local/cert.pem "https://127.0.0.1:8080/logs?id=sms-42"
```

`GET /metrics` считает по журналу число запросов разбора (`requests`), число ответов с ошибкой (`errors`), число ручных разборов (`manual_reviews`) и среднее время обработки (`average_response_ms`). При пустом журнале среднее время равно `null`. Внешний мониторинг может читать эти данные по HTTPS. В расчёт входят записи, сохранённые до перезапуска.

```powershell
curl.exe --cacert .local/cert.pem https://127.0.0.1:8080/metrics
```

Сервер добавляет в файл по одной записи на запрос разбора. Запись содержит время, код HTTP-ответа и длительность обработки до сохранения в журнале. ID и статус разбора добавляются, когда они известны. При ошибке записи сервер возвращает `500`.

```powershell
Get-Content adapters/outbound/log_storage.log -Encoding UTF8 -Tail 10
```
