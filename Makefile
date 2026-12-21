export GOMAXPROCS = 4
export GOFLAGS += -p=2

ACTIONLINT := github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
ZIZMOR := zizmor@1.33.1
YAMLLINT := yamllint@1.38.0

.PHONY: gate

gate:
	markdownlint-cli2 --config .config/markdownlint.jsonc "**/*.md" "#*/README.md"
	typos --config .config/typos.toml
	uvx $(YAMLLINT) -s -c .config/yamllint.yml .
	go run $(ACTIONLINT) -shellcheck= .github/workflows/*.yml
	uvx $(ZIZMOR) --pedantic .github/workflows
