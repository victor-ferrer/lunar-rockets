run-postgres:
	docker run --rm --name lunar-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=lunar_rockets -p 5432:5432 -d postgres


run-service:
	go run cmd/lunar_rockets/main.go

