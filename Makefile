ifeq ($(OS),Windows_NT)
	OS := Win
	EXT := .exe
else
	OS := $(shell uname -s)
	EXT := 
endif

client:
	go build -o bin/arkdy$(EXT) cmd/arkdy/main.go

relay:
	go build -o bin/arkdy-node$(EXT) cmd/arkdy-node/main.go
