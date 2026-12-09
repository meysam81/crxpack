# Contributing

Thanks for looking. crxpack is a small project with one maintainer, so a little coordination saves
both of us time.

- **Bugs:** open an issue with what you ran, what you expected and what happened. A fix is welcome
  as a pull request.
- **Features:** open an issue first. Not every idea fits, and it is better to find out before you
  write the code.
- **Security:** never in a public issue. See [SECURITY.md](SECURITY.md).

## Build and test

You need Go, the version in [go.mod](go.mod).

```sh
go build -o crxpack .
go test -race -count=1 ./...
golangci-lint run
```

Keep it standard library only: a dependency would defeat the point of the tool.

## Pull requests

- Keep a pull request to one change, with tests for what it changes.
- Write commit messages as [Conventional Commits](https://www.conventionalcommits.org)
  (`fix: ...`, `feat: ...`): releases and the changelog are generated from them.

## How a release is made

release-please cuts the release from conventional commits. goreleaser then builds Linux and macOS
archives for amd64 and arm64, writes `checksums.txt` and one SPDX SBOM per archive, and cosign signs
the checksums keyless with the identity of `.github/workflows/release.yml` on `main`. A
build-provenance attestation covers every file in `checksums.txt`.

## License

By contributing you agree that your contribution is licensed under the
[Apache License 2.0](LICENSE), the license of this project.
