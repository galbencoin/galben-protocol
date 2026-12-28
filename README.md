# galben-protocol

Provides common Galben protocol definitions and binary encoding utilities.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/protocol`).

## Features

- Network configuration and consensus parameters
- Block timing and activation rules
- Binary encoding and decoding

## Network configuration

`NetworkConfig` identifies an existing network by its mode, 32-byte chain ID, genesis block hash and difficulty parameters. Its `Validate` method rejects missing identifiers, invalid difficulty parameters and a mode that does not match the compiled profile.

- `NewTestNetwork` uses the functional testing difficulty.
- `NewProductionNetwork` requires explicit difficulty parameters and has no fallback.
- `BlockRules` holds experimental testnet settings. The zero value selects the compiled rules. Other values are rejected outside testnet.

## Network build profiles

`CompiledNetworkMode` selects the production profile by default and the test profile with `-tags=testnet`. The same tag selects these values in other modules, so build every module with the same tag:

| Profile | Minimum block interval (`galben-block`) | Genesis issuances (`galben-monetary`) |
| --- | ---: | ---: |
| Production (default) | 300 s | 10 of 100 GLB |
| Testnet (`-tags=testnet`) | 10 s | 1,000 of 1 GLB |

Both profiles issue 1,000 GLB at genesis. Use the original signed genesis of the selected profile, with its matching chain ID and genesis hash. A new testnet requires a different network configuration and a new data directory. Do not reuse or automatically erase an existing database.

## Block timing

Timestamps are in Unix seconds. An ordinary block activates at the next multiple of the block interval strictly after its creation time.

`BlockInterval.CheckBlock` returns one of these results:

| Status | Meaning |
| --- | --- |
| `TimeInvalid` | Creation precedes the activation of the parent, or the activation timestamp is wrong. |
| `PendingValidation` | The creation time is more than 60 seconds ahead of the local clock. |
| `PendingActivation` | The block can be validated but not yet incorporated. |
| `TimeReady` | The activation time has been reached. |

`WithinClockLimit` applies the same 60-second limit to standalone transactions. `BlockInterval.CheckGenesis` requires an aligned timestamp equal to the activation timestamp and does not read the local clock.

## Binary encoding

`Encoder` appends big-endian integers and fixed-size fields without padding or length prefixes. `Decoder` reads one frame. A failed read consumes no bytes, and `Finish` returns `ErrTrailingData` if any bytes remain.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The `galben-poas-pow` and `galben-monetary` module versions pinned in `go.mod`, from the module cache or a configured proxy, or their sibling checkouts in a local Go workspace.

## Testing

Run both build profiles from this repository directory:

```sh
go test ./...
go test -tags=testnet ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
