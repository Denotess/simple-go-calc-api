# Go calc api
I made a simple go api, with template rendering for the purpouse of learning the usage of gin module with Go

## Prerequisites
- Go
- Gin

## Usage
```bash
git clone https://github.com/Denotess/simple-go-calc-api
```
```bash
go mod tidy
```
```bash
go run main.go
```

## Endpoints
- GET    /index - renders the template
- GET    /ping - health check
- POST   /index - passes the numbers from the forms and displays the sum