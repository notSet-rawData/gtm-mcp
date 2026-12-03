#!/usr/bin/env node
'use strict';

/**
 * gtm-mcp - npx launcher for the GTM MCP Server.
 *
 * Downloads the prebuilt Go binary that matches this package's version from the
 * project's GitHub Releases, verifies its SHA-256 checksum, caches it, and runs
 * it with the arguments you pass (e.g. `npx -y @notset/gtm-mcp -stdio`).
 *
 * Design notes:
 *  - stdout belongs to the MCP JSON-RPC stream, so every message of this script
 *    goes to stderr.
 *  - The binary is pinned to the package version (tag v<version>), never "latest",
 *    so a release can't change what an installed launcher executes.
 *  - Nothing is executed unless its checksum matches checksums.txt from the same release.
 *  - Set GTM_MCP_BIN to run a binary you built yourself (skips the download).
 */

const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn, spawnSync } = require('node:child_process');

const { version } = require('../package.json');

const OWNER = 'notSet-rawData';
const REPO = 'gtm-mcp';
const BINARY = 'gtm-mcp';

// Names must match the archives produced by .goreleaser.yaml.
const PLATFORMS = { linux: 'Linux', darwin: 'Darwin', win32: 'Windows' };
const ARCHS = { x64: 'x86_64', arm64: 'arm64' };

const isWindows = process.platform === 'win32';

function log(message) {
  console.error(`[gtm-mcp] ${message}`);
}

function fail(message) {
  log(message);
  process.exit(1);
}

function cacheRoot() {
  if (isWindows) {
    return path.join(process.env.LOCALAPPDATA || path.join(os.homedir(), 'AppData', 'Local'), 'gtm-mcp');
  }
  return path.join(process.env.XDG_CACHE_HOME || path.join(os.homedir(), '.cache'), 'gtm-mcp');
}

async function download(url) {
  const response = await fetch(url, { redirect: 'follow' });
  if (!response.ok) {
    throw new Error(`HTTP ${response.status} downloading ${url}`);
  }
  return Buffer.from(await response.arrayBuffer());
}

// checksums.txt lines look like: "<sha256>  <file name>"
function expectedChecksum(checksums, fileName) {
  for (const line of checksums.split('\n')) {
    const [hash, name] = line.trim().split(/\s+/);
    if (name === fileName && /^[0-9a-f]{64}$/i.test(hash)) {
      return hash.toLowerCase();
    }
  }
  return null;
}

function extract(archivePath, destDir) {
  // bsdtar (macOS, Windows 10+) and GNU tar both detect gzip and zip on read.
  const result = spawnSync('tar', ['-xf', archivePath, '-C', destDir], { stdio: ['ignore', 'ignore', 'pipe'] });
  if (result.error || result.status !== 0) {
    const detail = result.error ? result.error.message : String(result.stderr || '').trim();
    throw new Error(`could not extract the archive (${detail || `tar exited with ${result.status}`})`);
  }
}

async function ensureBinary() {
  if (process.env.GTM_MCP_BIN) {
    return process.env.GTM_MCP_BIN;
  }

  const platform = PLATFORMS[process.platform];
  const arch = ARCHS[process.arch];
  if (!platform || !arch) {
    throw new Error(`unsupported platform ${process.platform}/${process.arch}`);
  }

  const binaryName = isWindows ? `${BINARY}.exe` : BINARY;
  const versionDir = path.join(cacheRoot(), `v${version}`);
  const binaryPath = path.join(versionDir, binaryName);
  if (fs.existsSync(binaryPath)) {
    return binaryPath;
  }

  const archiveName = `${BINARY}_${platform}_${arch}.${isWindows ? 'zip' : 'tar.gz'}`;
  const base = `https://github.com/${OWNER}/${REPO}/releases/download/v${version}`;
  log(`first run: downloading gtm-mcp v${version} for ${platform}/${arch}`);

  const [archive, checksums] = await Promise.all([
    download(`${base}/${archiveName}`),
    download(`${base}/checksums.txt`),
  ]);

  const want = expectedChecksum(checksums.toString('utf8'), archiveName);
  if (!want) {
    throw new Error(`checksums.txt does not list ${archiveName}`);
  }
  const got = crypto.createHash('sha256').update(archive).digest('hex');
  if (got !== want) {
    throw new Error(`checksum mismatch for ${archiveName} (expected ${want}, got ${got}); refusing to run it`);
  }

  // Extract into a private temp dir, then move it into place in one step, so an
  // interrupted run can never leave a half-written binary in the cache.
  fs.mkdirSync(path.dirname(versionDir), { recursive: true, mode: 0o700 });
  const tmpDir = fs.mkdtempSync(path.join(path.dirname(versionDir), '.download-'));
  try {
    const archivePath = path.join(tmpDir, archiveName);
    fs.writeFileSync(archivePath, archive, { mode: 0o600 });
    extract(archivePath, tmpDir);
    fs.rmSync(archivePath, { force: true });

    const extracted = path.join(tmpDir, binaryName);
    if (!fs.existsSync(extracted)) {
      throw new Error(`${binaryName} not found inside ${archiveName}`);
    }
    if (!isWindows) {
      fs.chmodSync(extracted, 0o755);
    }

    try {
      fs.renameSync(tmpDir, versionDir);
    } catch (error) {
      // Another launcher may have finished first; that's fine if its binary is there.
      if (!fs.existsSync(binaryPath)) {
        fs.rmSync(versionDir, { recursive: true, force: true });
        fs.renameSync(tmpDir, versionDir);
      }
    }
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }

  log('download verified and cached');
  return binaryPath;
}

async function main() {
  let executable;
  try {
    executable = await ensureBinary();
  } catch (error) {
    fail(`could not get the gtm-mcp binary: ${error.message}`);
  }

  // stdio: 'inherit' hands stdin/stdout straight to the server, which is what MCP needs.
  const child = spawn(executable, process.argv.slice(2), { stdio: 'inherit', env: process.env });

  for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) {
    process.on(signal, () => child.kill(signal));
  }
  child.on('error', (error) => fail(`could not start ${executable}: ${error.message}`));
  child.on('exit', (code, signal) => process.exit(code ?? (signal ? 1 : 0)));
}

main();
