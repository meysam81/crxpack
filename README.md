<h1 align="center">crxpack</h1>

<p align="center">
  <strong>Signs a Chrome extension zip as a CRX3 package, for the Chrome Web Store's verified uploads. It uses only the Go standard library, so no third-party code ever touches your signing key.</strong>
</p>

<p align="center">
  <a href="https://github.com/meysam81/crxpack/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/meysam81/crxpack/ci.yml?branch=main&label=CI&logo=githubactions&logoColor=white&style=flat-square"></a>
  <a href="https://github.com/meysam81/crxpack/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/meysam81/crxpack?label=release&logo=github&style=flat-square"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/meysam81/crxpack?style=flat-square"></a>
  <a href="https://developer.mend.io/github/meysam81/crxpack"><img alt="Renovate" src="https://img.shields.io/badge/renovate-enabled-1f8b4c?logo=renovatebot&logoColor=white&style=flat-square"></a>
  <br>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/meysam81/crxpack?logo=go&logoColor=white&style=flat-square"></a>
  <a href="main.go"><img alt="Dependencies: none" src="https://img.shields.io/badge/dependencies-none-2ea44f?style=flat-square"></a>
  <a href="#install"><img alt="Releases signed with cosign" src="https://img.shields.io/badge/releases-cosign%20signed-2ea44f?logo=sigstore&logoColor=white&style=flat-square"></a>
</p>

The Chrome Web Store needs a signed CRX once an item opts into verified uploads. crxpack wraps your
extension zip in a CRX3 package signed with your RSA key and prints the extension id that key
yields. It imports nothing outside the Go standard library, so no third-party code ever sees the
key. [meysam81/extension-publish](https://github.com/meysam81/extension-publish) runs crxpack in
CI.

```console
$ export CHROME_SIGNING_PRIVATE_KEY="$(cat key.pem)"
$ crxpack extension.zip extension.crx
Wrote extension.crx (extension id femifekklmhdpandfojpkkaiidodfbmg)
```

That output is real, from a throwaway 2048-bit key and a one-file zip.

## Use

```sh
export CHROME_SIGNING_PRIVATE_KEY="$(cat key.pem)" # the PEM itself: RSA, 2048 bits or more, PKCS#1 or PKCS#8
crxpack extension.zip extension.crx
crxpack -version
```

The key comes from the environment, never from an argument, so it stays out of process listings and
shell history. A key that is not RSA, is shorter than 2048 bits, or is not PEM makes crxpack exit
with status 1 and an error on stderr.

## Install

Download an archive from the [latest release](https://github.com/meysam81/crxpack/releases/latest)
(Linux and macOS, amd64 and arm64, named `crxpack_<version>_<os>_<arch>.tar.gz`), then check it
before running it:

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity https://github.com/meysam81/crxpack/.github/workflows/release.yml@refs/heads/main \
  --certificate-github-workflow-repository meysam81/crxpack \
  checksums.txt
sha256sum --ignore-missing -c checksums.txt
gh attestation verify crxpack_<version>_<os>_<arch>.tar.gz --repo meysam81/crxpack
```

Each archive also has an SPDX SBOM next to it on the release page.

Or build it from source: `go install github.com/meysam81/crxpack@latest`. A binary built that way
reports `dev` for `crxpack -version`; only the release archives carry the version number.

---

If crxpack saved you from handing your signing key to someone else's code, a
[star](https://github.com/meysam81/crxpack) helps other people find it.
