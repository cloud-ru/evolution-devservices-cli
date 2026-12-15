#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const { spawn } = require('node:child_process');
const { binaryPath } = require('../scripts/lib');

const binary = binaryPath();

if (!fs.existsSync(binary)) {
  console.error('eds: binary is missing — npm scripts may have been disabled.');
  console.error(
    'Reinstall with npm scripts enabled, or use the standalone installer: ' +
      'https://github.com/cloud-ru/evolution-devservices-cli#installation',
  );
  process.exit(1);
}

const child = spawn(binary, process.argv.slice(2), { stdio: 'inherit' });

for (const signal of ['SIGINT', 'SIGTERM']) {
  process.on(signal, () => child.kill(signal));
}

child.on('error', (err) => {
  console.error(`eds: failed to start: ${err.message}`);
  process.exitCode = 1;
});

child.on('exit', (code) => {
  process.exitCode = code === null ? 1 : code;
});
