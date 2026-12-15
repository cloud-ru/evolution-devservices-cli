#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const { version } = require('../package.json');
const { assetName, binaryPath, releaseBaseUrl } = require('./lib');

async function download(url) {
  const response = await fetch(url, {
    redirect: 'follow',
    signal: AbortSignal.timeout(120_000),
  });
  if (!response.ok) {
    throw new Error(`download ${url}: HTTP ${response.status} ${response.statusText}`);
  }
  return Buffer.from(await response.arrayBuffer());
}

function expectedChecksum(checksums, asset) {
  for (const line of checksums.toString('utf8').split(/\r?\n/)) {
    const fields = line.trim().split(/\s+/);
    if (fields.length >= 2 && path.basename(fields[1]) === asset) {
      return fields[0].toLowerCase();
    }
  }
  return null;
}

function sha256(bytes) {
  return crypto.createHash('sha256').update(bytes).digest('hex');
}

async function main() {
  const asset = assetName();
  const destination = binaryPath();
  const base = releaseBaseUrl(version);

  const checksums = await download(`${base}/checksums.txt`);
  const expected = expectedChecksum(checksums, asset);
  if (!expected) {
    throw new Error(`${asset} is not listed in the release checksums.txt`);
  }

  fs.mkdirSync(path.dirname(destination), { recursive: true });

  if (fs.existsSync(destination) && sha256(fs.readFileSync(destination)) === expected) {
    console.log(`eds: ${asset} already installed and verified (v${version})`);
    return;
  }

  const binary = await download(`${base}/${asset}`);
  const actual = sha256(binary);
  if (actual !== expected) {
    throw new Error(
      `checksum mismatch for ${asset}: expected ${expected}, got ${actual}`,
    );
  }

  fs.writeFileSync(destination, binary);
  if (process.platform !== 'win32') {
    fs.chmodSync(destination, 0o755);
  }
  console.log(`eds: installed ${asset} (v${version})`);
}

main().catch((err) => {
  console.error(`eds: installation failed: ${err.message}`);
  console.error(
    'Reinstall with npm scripts enabled, or use the standalone installer: ' +
      'https://github.com/cloud-ru/evolution-devservices-cli#installation',
  );
  process.exitCode = 1;
});
