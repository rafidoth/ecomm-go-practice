
DB_NAME=pg_ecomm

server: 
	go run cmd/api/main.go

postgres:
	 docker run --name $(DB_NAME) -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=passwd -d postgres:12-alpine

createdb:
	docker exec -it $(DB_NAME) createdb $(DB_NAME)

dropdb:
	docker exec -it $(DB_NAME) dropdb $(DB_NAME) 

psql: 
	docker exec -it $(DB_NAME) psql

migration:
	goose -s create $(name) sql

.PHONY: createdb, dropdb, postgres





