export GOMAXPROCS = 4
export GOFLAGS += -p=2

ACTIONLINT := github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
ZIZMOR := zizmor@1.33.1

.PHONY: gate

gate:
	go run $(ACTIONLINT) -shellcheck= .github/workflows/*.yml
	uvx $(ZIZMOR) --pedantic .github/workflows
