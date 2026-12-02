# Лабораторная работа 7

CI/CD для Go-сервиса сотрудников из ЛР6. Индивидуальный вариант 6: безопасность.

[![CI](https://github.com/Diana130613/devops-lab7/actions/workflows/ci.yml/badge.svg)](https://github.com/Diana130613/devops-lab7/actions/workflows/ci.yml)
[![Docker](https://github.com/Diana130613/devops-lab7/actions/workflows/docker.yml/badge.svg)](https://github.com/Diana130613/devops-lab7/actions/workflows/docker.yml)

## Что проверяет CI

При push в main, при pull request и по ручному запуску выполняются:

- Сборка и тесты с детектором гонок на Go 1.26.x и 1.27.x.
- Проверка форматирования и golangci-lint.
- go vet, govulncheck и gosec для варианта 6.
- Сохранение покрытия coverage.out, HTML-отчёта и результатов проверки безопасности.
- Кэширование модулей и результатов компиляции отдельно для каждой версии Go.

Для защиты ветки используется обязательная итоговая проверка `CI required`.
Она проходит только после успешных тестов, линтинга и security.

В примере методички указаны Go 1.21/1.22. В сохранённом проекте ЛР6 зависимости
grpc v1.85.0 и x/net v0.60.0 требуют Go 1.26. Поэтому матрица адаптирована к
1.26/1.27, а автоматическое переключение toolchain в ней отключено
(`GOTOOLCHAIN=local`). Проверяются именно две указанные версии.
Проверка безопасности и Docker используют Go 1.27.4: установленная локально
1.27.1 содержит известные уязвимости стандартной библиотеки.

## Docker

Dockerfile содержит два этапа. В первом собирается Linux-бинарник, во втором
он запускается в Alpine от непривилегированного пользователя. В контейнере
сервер слушает все интерфейсы; на компьютере по умолчанию только localhost.

```powershell
docker build -t employee-service:local .
docker run --rm -p 127.0.0.1:18080:8080 -p 127.0.0.1:19090:9090 employee-service:local
```

В отдельном терминале:

```powershell
curl.exe -sS -X POST http://127.0.0.1:18080/employees -H "Content-Type: application/json" --data-binary "@samples/create-employee.json"
```

Образ собирается на PR без публикации. После успешного CI в main собирается
проверенный коммит; при наличии секретов образ отправляется в Docker Hub
с тегами `main` и `sha-<short>`. Ошибка CI не разрешает публикацию.

Для публикации нужны Repository secrets:

- `DOCKERHUB_USERNAME`: логин Docker Hub.
- `DOCKERHUB_TOKEN`: Docker Hub Access Token с правом записи.

Пока аккаунт не создан, Docker workflow проверяет сборку и явно сообщает, что
публикация не выполнена. Зелёная сборка образа сама по себе не доказывает push.
После добавления секретов нужно повторно запустить CI.

## Локальная проверка

```powershell
go build ./...
go vet ./...
go test -v -race '-coverpkg=./...' '-coverprofile=coverage.out' '-covermode=atomic' ./...
go tool cover '-func=coverage.out'
go tool cover '-html=coverage.out'
```

На Windows для `-race` нужен GCC и `CGO_ENABLED=1`. В GitHub Actions используется
Linux runner с готовым компилятором. Тесты не используют занятые порты: HTTP
проверяется через httptest, gRPC через in-memory bufconn.

## Что проверяют тесты

`integration_test.go` проверяет создание через HTTP и чтение через gRPC,
изменение должности в обе стороны, назначение уникальных ID и даты приёма,
ошибочный JSON, отсутствие сотрудника, HTTP-статусы и gRPC NotFound.
`repository/memory_test.go` проверяет 50 параллельных операций с хранилищем.

Профиль покрытия включает весь проект, в том числе сгенерированный protobuf-код
и main. Поэтому процент общего покрытия ниже покрытия сервисных функций.

## Проверка защиты ветки

Правило main должно требовать pull request и успешную проверку `CI required`.
Для демонстрации создаётся отдельная ветка с намеренной ошибкой линтера;
после фиксации ошибки CI становится зелёным и PR можно принять.
Защита приватных репозиториев зависит от тарифа GitHub.

## Кэширование

Для каждой версии Go кэшируются `~/go/pkg/mod` и `~/.cache/go-build`.
В ключ включены версия Go, хэш go.sum и SHA коммита. Restore-prefix позволяет
восстановить кэш предыдущего коммита и сохранить обновлённый кэш нового.
Сравнивать следует время шагов и полное время двух реальных запусков.

## Запуск без Docker

```powershell
go run .
```

HTTP: `127.0.0.1:8080`, gRPC: `127.0.0.1:9090`.
Хранилище находится в памяти и очищается после остановки приложения.
