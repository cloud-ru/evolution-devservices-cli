'use strict';

const path = require('node:path');

const REPO = 'cloud-ru/evolution-devservices-cli';

// Names of the raw binary assets published by GoReleaser (formats: binary).
const ASSETS = {
  'darwin-amd64': 'eds-darwin-amd64',
  'darwin-arm64': 'eds-darwin-arm64',
  'linux-amd64': 'eds-linux-amd64',
  'linux-arm64': 'eds-linux-arm64',
  'windows-amd64': 'eds-windows-amd64.exe',
};

// Node reports process.arch as x64/arm64; GoReleaser names assets amd64/arm64.
const NODE_ARCH_TO_GO = {
  x64: 'amd64',
  arm64: 'arm64',
};

function platformKey(platform, arch) {
  const os = platform === 'win32' ? 'windows' : platform;
  const goarch = NODE_ARCH_TO_GO[arch] ?? arch;
  const key = `${os}-${goarch}`;
  if (!Object.hasOwn(ASSETS, key)) {
    throw new Error(
      `unsupported platform ${platform}/${arch}; ` +
        `supported: ${Object.keys(ASSETS).join(', ')}`,
    );
  }
  return key;
}

function assetName(platform = process.platform, arch = process.arch) {
  return ASSETS[platformKey(platform, arch)];
}

function releaseBaseUrl(version) {
  return `https://github.com/${REPO}/releases/download/v${version}`;
}

function packageRoot() {
  return path.resolve(__dirname, '..');
}

function binaryPath(platform = process.platform, arch = process.arch) {
  // Deliberately outside of `bin/`: npm's `files` allowlist only includes
  // `bin/` and `scripts/`, so the downloaded binary is never packed.
  return path.join(packageRoot(), '.cache', assetName(platform, arch));
}

module.exports = { REPO, ASSETS, assetName, releaseBaseUrl, binaryPath };
