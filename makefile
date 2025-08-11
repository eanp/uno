APP=uno

.PHONY: build run dev up down logs sh curl

build:
	docker build -t $(APP):dev .

run:
	docker run --rm -p 8080:8080 -v $(PWD)/public/pdfs:/srv/public/pdfs --name $(APP) $(APP):dev

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

sh:
	docker exec -it uno sh

curl:
	curl -s http://localhost:8080/healthz && echo
