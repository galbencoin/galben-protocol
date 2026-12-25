# galben-protocol

Provides common Galben protocol definitions and binary encoding utilities.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/protocol`).

## Features

- Network configuration and consensus parameters
- Block timing and activation rules
- Binary encoding and decoding

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
