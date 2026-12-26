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

### Network build profiles

The default build uses the production consensus profile (300-second block
interval and 10 genesis issuances of 100 GLB). Build with `-tags=testnet`
to use the test network profile (10 seconds and 1,000 issuances of 1 GLB).
Both profiles issue 1,000 GLB at genesis. The selected network mode must match
`CompiledNetworkMode`; mismatches are rejected during configuration validation.

The new testnet genesis is incompatible with the previous testnet genesis and
history. Use the original signed genesis for the selected profile, with its
matching chain ID and genesis hash. A new testnet requires a distinct network
configuration and a fresh data directory; do not reuse or automatically erase
the old database.
