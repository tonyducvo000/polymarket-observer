
### 0.9 Add a Makefile (optional but recommended)
Create `Makefile`:
```make
run:
	go run ./cmd/observer

test:
	go test ./...

race:
	go test -race ./...

