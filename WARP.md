# Работа с репозиторием

Требуется Go 1.26 или новее. Запуск и проверка из корня репозитория:

```sh
go run ./cmd/vps-manager-tui --config demo/servers.example.json
go test ./...
```

Для проверки установки используйте `sh install-go.sh`. Сценарий скачивает архив релиза и проверяет его контрольную сумму. GoReleaser собирает бинарники для Linux и macOS.
