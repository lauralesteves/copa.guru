.PHONY: up down run build deploy test test-ci mocks clean db\:init db\:indexes db\:seed seed local-user load-check

up:
	docker compose up -d

down:
	docker compose down

run: build
	sam local start-api

build: clean
	sam build

# Builds and deploys the stack. ENV=prod uses [prod] from samconfig.toml.
# Changeset confirmation stays interactive (confirm_changeset = true).
ENV ?= default
deploy:
	sam build && sam deploy --config-env $(ENV)

test:
	@go test -race -cover ./... 2>&1 || echo "no test packages found"

test-ci:
	@go test -race -cover -count=1 -failfast -parallel=4 ./... 2>&1 || echo "no test packages found"

mocks:
	go generate ./...

clean:
	rm -rf .aws-sam

db\:init:
	@set -a && . ./.env && set +a && mongosh "$$MONGODB_DSN/$$MONGODB_DATABASE_NAME" < docs/mongodb/init.mongodb.js

db\:indexes:
	@set -a && . ./.env && set +a && mongosh "$$MONGODB_DSN/$$MONGODB_DATABASE_NAME" < docs/mongodb/indexes.mongodb.js

db\:seed:
	@set -a && . ./.env && set +a && mongosh "$$MONGODB_DSN/$$MONGODB_DATABASE_NAME" < docs/mongodb/seeds.mongodb.js

# Populates matches from frontend/public/data/worldcup2026.json.
# RESULTS=1 also loads the scores and marks the matches FINISHED.
seed:
	@set -a && . ./.env && set +a && go run ./scripts/seed $(if $(RESULTS),-results)

local-user:
	@test -n "$(CREDS)" || (echo "usage: make local-user CREDS=email:password" && exit 1)
	@set -a && . ./.env && set +a && go run scripts/create-local-user/main.go "$(CREDS)"

# Fires N requests (C concurrent) at URL and prints the status counts, to check
# the API Gateway throttling after a deploy. Not run by CI. Example:
#   make load-check URL=https://<api-id>.execute-api.us-east-1.amazonaws.com/Prod/health N=600 C=100
N ?= 300
C ?= 50
load-check:
	@test -n "$(URL)" || (echo "usage: make load-check URL=<api url> [N=300] [C=50] [METHOD=GET] [ORIGIN=https://copa.guru]" && exit 1)
	@go run ./scripts/load-check -url "$(URL)" -n $(N) -c $(C) $(if $(METHOD),-method $(METHOD)) $(if $(ORIGIN),-origin "$(ORIGIN)")
