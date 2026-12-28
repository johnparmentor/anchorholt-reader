# Anchorholt Reader

A small Go service that displays a local [Anchorholt](https://github.com/johnparmentor/anchorholt) documentation bundle over a Unix socket. It renders text through Go's HTML templates, needs no network access, and can validate a replacement before it goes live.

## How it works

Mount a trusted directory at `/book` read-only. Put a regular UTF-8 JSON file named `current.json` there with six string fields. The maximum bundle size is 512 KiB.

```json
{
  "Tag": "v1.0.0",
  "Commit": "1234567890123456789012345678901234567890",
  "Readme": "Quick start",
  "Guide": "Update one service at a time.",
  "Host": "{}",
  "Candidate": "{}"
}
```

| GET path | Response |
| --- | --- |
| `/` | Escaped documentation and examples |
| `/ready` | SHA-256 of the current bundle after a render check |
| `/validate` | Same check on a staged `candidate.json` |

The service returns HTTP 503 if the selected file cannot be read or rendered. The digest identifies the bytes read. The caller is responsible for verifying the publisher, release and file authenticity.

## Build and test

Use Go 1.27 and Linux. The smoke test also needs Docker, Bash and curl.

```sh
go test ./...
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o reader .
bash smoke.sh
```

The smoke test builds a scratch image and runs it as UID and GID 65532 without networking or Linux capabilities. Use a dedicated, empty, writable directory mounted at `/endpoint`. Keep its parent private. Access to the socket is controlled by that directory because the socket itself allows connections across user namespaces. Never expose the socket to untrusted users. The bundle directory should contain only trusted regular files.

## Releases

The workflow builds and tests on hosted Linux ARM64. A version tag such as `v1.0.0` runs a separate publishing job that checks the executable digest and attaches `reader-linux-arm64` to a GitHub release. The binary needs executable permissions before building the image.

## Roadmap

Enable immutable GitHub releases for future versions. Stage the ARM64 binary and license files together, verify them, then publish. Keep the version tag protections in place.

**Completion test.** Confirm GitHub reports the next published release as immutable. Verify its tag points to the reviewed commit, the downloaded binary matches both CI builds, and the deployment host accepts the release and passes its health check.

Licensed under [Apache 2.0](LICENSE).
