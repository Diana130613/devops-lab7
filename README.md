# Сервис сотрудников
[![CI](https://github.com/Diana130613/devops-lab7/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Diana130613/devops-lab7/actions/workflows/ci.yml)

Лабораторная работа 7 по настройке CI/CD в GitHub Actions.

Сервис позволяет:
- создать сотрудника;
- получить сотрудника по ID;
- изменить должность.

Запросы принимаются через HTTP и gRPC.
Данные хранятся в памяти и удаляются после остановки программы.

## Запуск

Для запуска требуется Go 1.26 или новее.

Из папки проекта:

```powershell
go run .
```

HTTP доступен на localhost:8080, gRPC на localhost:9090.

## Тесты

```powershell
go test ./...
```