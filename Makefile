
build:
	go build -o bin/account-service ./src/cmd/main

run:
	PORT=8080 DB_HOST=localhost DB_USER=account_user DB_PASS=account_pass DB_NAME=account_db ./bin/account-service

docker-build:
	docker build -t account-service .

docker-run:
	docker-compose up
