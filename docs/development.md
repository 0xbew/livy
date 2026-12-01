# Build and test

```sh
go vet ./...
go test ./...
go build -o bin/livy ./cmd/livy
```

The module's one dependency is [`github.com/0xbew/scrub`](https://github.com/0xbew/scrub) (public).

