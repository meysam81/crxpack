# crxpack

Wraps a Chrome extension zip in a CRX3 package signed with your RSA key and
prints the extension id that key yields. Standard library only, so no
third-party code ever sees the key.

The Chrome Web Store needs a signed CRX once an item opts into verified
uploads. [meysam81/extension-publish](https://github.com/meysam81/extension-publish)
runs crxpack in CI.

## Use

```sh
export CHROME_SIGNING_PRIVATE_KEY="$(cat key.pem)" # the PEM itself: RSA, 2048 bits or more, PKCS#1 or PKCS#8
crxpack extension.zip extension.crx
crxpack -version
```

The key comes from the environment, never from an argument, so it stays out of
process listings and shell history.

## Install

Download a release, then check it before running it:

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity https://github.com/meysam81/crxpack/.github/workflows/release.yml@refs/heads/main \
  --certificate-github-workflow-repository meysam81/crxpack \
  checksums.txt
sha256sum --ignore-missing -c checksums.txt
gh attestation verify crxpack_<version>_<os>_<arch>.tar.gz --repo meysam81/crxpack
```

Or build it from source: `go install github.com/meysam81/crxpack@latest`.

## Releases

release-please cuts the release from conventional commits; goreleaser builds
linux and darwin, amd64 and arm64, writes `checksums.txt` and one SPDX SBOM per
archive, and cosign signs the checksums keyless with the identity of
`.github/workflows/release.yml` on `main`. A build-provenance attestation
covers every file in `checksums.txt`.

## License

[Apache-2.0](LICENSE)
