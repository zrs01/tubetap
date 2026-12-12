# tubetap

TODO: project description.

## Layout

```
cmd/tubetap/        entrypoint
```

## Usage

```sh
go run ./cmd/tubetap            # prints Hello, World!
make test                       # run tests
make build                      # build native binary to bin/
make build-windows              # windows/amd64 + windows/arm64 .exe (static, -s -w)
make build-all                  # all of the above + linux/amd64
```

Cross-platform: pure stdlib, no CGO — Windows artifacts are static PE binaries.
