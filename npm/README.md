# @cloud-ru/eds

npm wrapper for the [`eds`](https://github.com/cloud-ru/evolution-devservices-cli)
CLI. The package itself contains only a small launcher: on install it downloads
the official binary for your OS/arch from the matching GitHub Release and
verifies its SHA-256 checksum against the release's `checksums.txt`.

Requires Node.js 18+.

```bash
npx -y @cloud-ru/eds@latest version
npx -y @cloud-ru/eds@latest repo list
```

The version of this package always matches the git tag of the release it
downloads (the tag's leading `v` is stripped).

If npm scripts are disabled (`--ignore-scripts`), the binary will not be
installed. Reinstall with scripts enabled, or use the
[standalone installer](https://github.com/cloud-ru/evolution-devservices-cli#installation).
