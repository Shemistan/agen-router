# Форматирование кода
fmt:
	go fmt ./...
	gofumpt -l -w .

# Автоматическая сортировка импортов на 3 блока:
# 1. Стандартные Go импорты
# 2. Внешние импорты
# 3. Внутренние импорты проекта
fmt-imports:
	gci write --skip-generated -s standard -s default -s "prefix(github.com/Shemistan/agen-router)" .

# Запуск линтера
lint:
	golangci-lint cache clean
	golangci-lint run ./...

# Автоматическое исправление проблем линтера
lint-fix:
	golangci-lint run --fix ./...

test:
	go clean -testcache
	go test -race -coverprofile="coverage.out" -covermode=atomic ./...
	go tool cover -html="coverage.out"

check: fmt-imports fmt lint test
