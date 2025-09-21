LOCAL_BIN=$(CURDIR)/bin

all: install-deps lint vet

vet:
	go vet ./...

lint:
	$(LOCAL_BIN)/golint ./...

install-deps:
	GOBIN=$(LOCAL_BIN) go install golang.org/x/lint/golint@latest
