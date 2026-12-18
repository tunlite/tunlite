#!/usr/bin/env node
// Standalone bridge for Node 0.10.3 users. No npm dependencies.
'use strict';

const { createHash } = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const readline = require('node:readline/promises');
const { execFileSync } = require('node:child_process');
const { isDeepStrictEqual } = require('node:util');
const { setTimeout: delay } = require('node:timers/promises');

const usage = `Usage:
  node tunlite-migrate.js [--old PATH] [--config FILE] --export FILE
  node tunlite-migrate.js [--old PATH] [--config FILE] [--new /path/to/tunlite] [--dry-run]

--old defaults to tunlite on PATH. Downloads v1.0.0 from GitHub unless --new or --export is supplied.
Live migration installs it separately at ~/.local/tunlite-v1/bin/tunlite.
Use --new to supply an absolute path to an existing verified v1 binary.
Export creates a new file. Dry-run validates and previews without stopping anything.
Custom config files are for export or dry-run only. Live migration requires a
terminal and independent access to this machine. Never switch your only way in.`;

function options(args) {
  const opts = {};
  while (args.length) {
    const key = args.shift();
    if (Object.hasOwn(opts, key)) throw Error(usage);
    if (key === '--dry-run') opts[key] = true;
    else if (['--old', '--new', '--config', '--export'].includes(key) &&
             args[0] && !args[0].startsWith('--')) opts[key] = args.shift();
    else throw Error(usage);
  }
  if (opts['--export'] ? opts['--new'] || opts['--dry-run'] : opts['--new'] && !path.isAbsolute(opts['--new'])) {
    throw Error(usage);
  }
  return opts;
}

function defaultConfig() {
  const { TUNLITE_HOME, XDG_CONFIG_HOME, APPDATA } = process.env;
  if (TUNLITE_HOME) return path.resolve(TUNLITE_HOME, 'config/config.json');
  const base = process.platform === 'win32'
    ? APPDATA || path.join(os.homedir(), 'AppData/Roaming')
    : XDG_CONFIG_HOME || path.join(os.homedir(), '.config');
  return path.resolve(base, 'tunlite/config.json');
}

function convert({ version, tunnels }) {
  if (version !== 1 || !Array.isArray(tunnels) || !tunnels.length) {
    throw Error('Expected a non-empty 0.10.3 export. Check the old CLI and config path.');
  }
  const names = new Set();
  const items = tunnels.map(t => {
    const { name, tags, host, port, forwards, identityFile, jump, sshOptions } = t;
    if (typeof name !== 'string' || !/^[a-zA-Z0-9][a-zA-Z0-9._-]{0,62}$/.test(name) ||
        name === 'all' || names.has(name)) {
      throw Error(`Invalid, reserved or duplicate name: ${JSON.stringify(name)}`);
    }
    names.add(name);
    if (!Array.isArray(tags) || tags.length > 1 || (tags.length && !/^[a-zA-Z0-9._-]{1,63}$/.test(tags[0]))) {
      throw Error(`${name}: v1 supports one group. Choose one valid tag in a config copy and export with --config.`);
    }
    if (typeof t.enabled !== 'boolean' || !host || !Array.isArray(forwards) || !forwards.length ||
        forwards.some(f => !['local', 'remote', 'dynamic'].includes(f.type))) {
      throw Error(`${name}: unsupported tunnel. Verify the original settings.`);
    }
    if (identityFile && !path.isAbsolute(identityFile) && !identityFile.startsWith('~/')) {
      throw Error(`${name}: supply an absolute identity file path or use ~/.`);
    }
    const config = { host, port, forwards };
    if (identityFile) config.identityFile = identityFile;
    if (jump.length) config.jump = jump;
    if (sshOptions.length) config.sshOptions = sshOptions;
    return { kind: 'Connection', metadata: { name, group: tags[0] },
      spec: { driver: 'io.tunlite.ssh', config } };
  });
  return JSON.stringify({ configVersion: 1, kind: 'ConnectionList', items }, null, 2) + '\n';
}

// No shell, inherited input or password prompts (including legacy auto-key setup).
function run(binary, args, env = process.env) {
  try {
    return execFileSync(binary, args, {
      env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], maxBuffer: 16 * 1024 * 1024
    }).trim();
  } catch (err) {
    if (err.stdout && args[0] !== 'export') console.error(err.stdout.trim());
    throw Error(`${binary} ${args[0]} failed (${err.code || err.signal || err.status})`);
  }
}

function download(dir, live) {
  if (!['darwin', 'linux'].includes(process.platform) || !['x64', 'arm64'].includes(process.arch)) {
    throw Error('Automatic download supports macOS and Linux on x64 or arm64.');
  }
  const suffix = process.platform === 'darwin' ? 'macos' : 'linux_' + process.arch;
  const asset = `tunlite_1.0.0_${suffix}.tar.gz`;
  const base = 'https://github.com/tunlite/tunlite/releases/download/v1.0.0/';
  const bin = live ? path.join(os.homedir(), '.local/tunlite-v1/bin') : dir;
  fs.mkdirSync(bin, { recursive: true, mode: 0o700 });
  const temp = fs.mkdtempSync(path.join(bin, '.download-'));
  try {
    console.log(`Downloading ${asset} and verifying SHA-256…`);
    for (const name of ['SHA256SUMS', asset]) {
      run('curl', ['-q', '-fsSL', '--proto', '=https', '--max-time', '180',
        '-o', path.join(temp, name), base + name]);
    }
    const archive = path.join(temp, asset);
    const hash = createHash('sha256').update(fs.readFileSync(archive)).digest('hex');
    const matches = fs.readFileSync(path.join(temp, 'SHA256SUMS'), 'utf8').trim().split(/\r?\n/)
      .map(row => row.trim().split(/\s+/)).filter(fields => fields[1] === asset);
    if (matches.length !== 1 || matches[0].length !== 2 || matches[0][0] !== hash) {
      throw Error(`SHA-256 verification failed for ${asset}`);
    }
    const bytes = execFileSync('tar', ['-xOzf', archive, 'tunlite'], { maxBuffer: 64 * 1024 * 1024 });
    const binary = path.join(bin, 'tunlite');
    const staged = path.join(temp, 'tunlite');
    fs.writeFileSync(staged, bytes, { flag: 'wx', mode: 0o700 });
    if (JSON.parse(run(staged, ['version', '--json', '--non-interactive'])).version !== '1.0.0') {
      throw Error('Expected Tunlite v1.0.0 in the verified archive.');
    }
    try {
      fs.linkSync(staged, binary);
    } catch (err) {
      if (err.code !== 'EEXIST') throw err;
      if (!fs.lstatSync(binary).isFile() || !fs.readFileSync(binary).equals(bytes)) {
        throw Error(`Refusing to overwrite ${binary}. Use --new to select a verified v1 binary.`);
      }
    }
    if (live) console.log(`v1 binary: ${binary}`);
    return binary;
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function write(file, data) {
  fs.writeFileSync(file, data, { mode: 0o600, flag: 'wx' });
}

function importFile(next, file, tunnels, preview) {
  const result = JSON.parse(next('import', file, '--json', ...(preview ? ['--dry-run'] : [])));
  for (const c of result.conditions || []) console.warn(c.connection || '', c.message);
  if (result.outcome !== (preview ? 'planned' : 'applied') ||
      result.results?.length !== tunnels.length ||
      !tunnels.every((t, i) => result.results[i].connection === t.name && result.results[i].outcome === 'added')) {
    throw Error('Incomplete import. Inspect v1 status before continuing. Old tunnels are unchanged.');
  }
}

// Legacy disable can succeed even if daemon reload failed. Supervisor shutdown
// is asynchronous. Signal 0 only tests whether the original process exists.
async function verifyStopped(old, { name, pid }) {
  const status = JSON.parse(old('status', name, '--json'));
  const row = status.tunnels?.find(t => t.name === name);
  if (!status.daemon?.running || row?.enabled !== false || row.pid) {
    throw Error(`${name}: old daemon did not confirm disable`);
  }
  if (!Number.isSafeInteger(pid) || pid <= 0) return;
  for (let i = 0; i < 60; i++) {
    try { process.kill(pid, 0); }
    catch (err) {
      if (err.code === 'ESRCH') return;
      throw err;
    }
    await delay(100);
  }
  throw Error(`${name}: old SSH process still present`);
}

async function switchTunnel(tunnel, old, next, confirm) {
  const { name } = tunnel;
  if (!await confirm(`Switch ${name} to v1 autostart now? Expect a brief interruption. Only proceed with independent access.`)) {
    console.log(`${name}: skipped. Old settings unchanged. To switch later, follow docs/UPGRADE.md and skip add for this imported name.`);
    return;
  }
  const status = JSON.parse(old('status', name, '--json'));
  const active = status.tunnels?.find(t => t.name === name);
  if (!status.daemon?.running || !active?.enabled ||
      Object.keys(tunnel).some(k => k in active && !isDeepStrictEqual(active[k], tunnel[k]))) {
    throw Error(`${name}: old daemon missing or tunnel changed. Switch manually.`);
  }
  console.log(next('check', name));
  const current = JSON.parse(old('export', '--json')).tunnels.find(t => t.name === name);
  if (!isDeepStrictEqual(current, tunnel)) throw Error(`${name}: old config changed. Switch manually.`);
  let attemptedEnable = false;
  try {
    console.log(old('disable', name));
    await verifyStopped(old, active);
    attemptedEnable = true;
    console.log(next('enable', name));
    console.log(next('status', name));
    if (!await confirm(`Did real traffic through ${name} succeed? Check remote forwards from the remote end.`)) {
      throw Error(`${name}: traffic not confirmed`);
    }
  } catch (error) {
    console.error(`${name}: attempting rollback`);
    try {
      if (attemptedEnable) console.log(next('disable', name));
      console.log(old('enable', name));
      console.error('Old enable completed. Verify traffic before continuing.');
    } catch (rollback) {
      console.error(`Rollback incomplete: ${rollback.message}. Ensure v1 is stopped and ports are free, then run old enable ${name}.`);
    }
    throw error;
  }
}

async function main(args) {
  if (args.includes('--help') || args.includes('-h')) return console.log(usage);
  const opts = options(args);
  const config = path.resolve(opts['--config'] || process.env.TUNLITE_CONFIG || defaultConfig());
  const live = !opts['--export'] && !opts['--dry-run'];
  if (live && (config !== defaultConfig() || process.env.TUNLITE_SOCKET || !fs.lstatSync(config).isFile())) {
    throw Error('Custom config, symlink or daemon socket: use --export or --dry-run and switch manually.');
  }
  if (live && (!process.stdin.isTTY || !process.stdout.isTTY)) {
    throw Error('Interactive migration requires a terminal. Use --dry-run to preview.');
  }
  const old = (...args) => run(opts['--old'] || 'tunlite', args, { ...process.env, TUNLITE_CONFIG: config });
  if (old('version') !== '0.10.3') throw Error('Expected Node Tunlite 0.10.3. Supply --old PATH.');
  const snapshot = fs.readFileSync(config);
  const source = JSON.parse(old('export', '--json'));
  const data = convert(source);
  console.warn('v1 ignores ~/.ssh/config. Verify hosts, users, keys and jumps. Settings, webhooks, auto-key and enabled state are excluded from the export.');
  if (opts['--export']) {
    write(opts['--export'], data);
    return console.log(`Exported ${source.tunnels.length} connections. Run v1 validate on this file before importing, especially for SSH options.`);
  }
  const dir = fs.mkdtempSync(path.join(live ? os.homedir() : os.tmpdir(), '.tunlite-migration-'));
  const file = path.join(dir, 'connections.json');
  try {
    const binary = opts['--new'] || download(dir, live);
    const next = (...args) => run(binary, [...args, '--non-interactive']);
    if (opts['--new'] && !/^1\./.test(JSON.parse(next('version', '--json')).version)) {
      throw Error('Expected Tunlite v1 at --new.');
    }
    write(file, data);
    if (live) {
      write(path.join(dir, 'config.json'), snapshot);
      console.log(`Private backup (may contain secrets): ${dir}`);
    }
    for (const t of source.tunnels) console.log(t.name, t.enabled ? 'enabled' : 'disabled');
    const result = JSON.parse(next('validate', file, '--json'));
    if (result.outcome !== 'succeeded') throw Error('v1 validation failed');
    importFile(next, file, source.tunnels, true);
    if (!live) return console.log('Dry run passed. No tunnels changed.');
    const rl = readline.createInterface({ input: process.stdin, output: process.stdout });
    const interrupt = () => rl.close();
    rl.on('SIGINT', interrupt);
    const signals = ['SIGINT', 'SIGTERM', 'SIGHUP'];
    for (const signal of signals) process.on(signal, interrupt);
    const closed = new Promise(resolve => rl.once('close', () => resolve(null)));
    const confirm = async prompt => {
      const answer = await Promise.race([rl.question(prompt + ' [y/N] '), closed]);
      if (answer === null) throw Error('Input closed');
      return /^y(es)?$/i.test(answer.trim());
    };
    try {
      if (!await confirm(`Import ${source.tunnels.length} stopped connections into v1?`)) return;
      if (!fs.readFileSync(config).equals(snapshot)) throw Error('Config changed. Run again.');
      try {
        importFile(next, file, source.tunnels, false);
        for (const t of source.tunnels) {
          if (t.enabled) await switchTunnel(t, old, next, confirm);
        }
      } catch (error) {
        console.error('Inspect v1 status. Import only missing names from the backup connections.json. For existing names, follow docs/UPGRADE.md without add. Do not force a reimport.');
        throw error;
      }
      console.log('Verify all tunnels and login recovery before retiring the old CLI or daemon. Never use --purge.');
    } finally {
      for (const signal of signals) process.off(signal, interrupt);
      rl.close();
    }
  } finally {
    if (!live) fs.rmSync(dir, { recursive: true, force: true });
  }
}

main(process.argv.slice(2)).catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});
