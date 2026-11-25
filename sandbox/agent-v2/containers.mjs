import { execFile } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { promisify } from 'node:util';

const exec = promisify(execFile);
const image = 'tpb-agent-v2:1';
const limits = ['--pull=never', '--network=none', '--read-only', '--cap-drop=ALL',
  '--security-opt=no-new-privileges', '--pids-limit=64', '--memory=256m', '--memory-swap=256m',
  '--cpus=1', '--user=10001:10001', '--init', '--log-driver=none',
  '--tmpfs=/tmp:rw,nosuid,nodev,noexec,size=16m', '--workdir=/work'];

async function docker(args, { timeout = 15000, maxBuffer = 64 * 1024 } = {}) {
  return exec('docker', ['--context', 'default', ...args], {
    timeout, maxBuffer, env: { PATH: process.env.PATH },
  });
}

function bind(path, target) {
  if (path.includes(',') || path.includes('"')) throw new Error('Docker mount paths cannot contain a comma or quote');
  return ['--mount', `type=bind,source=${path},target=${target},readonly`];
}

export async function createSandbox(fixture) {
  const name = `tpb-v2-${randomUUID()}`;
  const keeper = `${name}-keeper`;
  const work = (readonly = false) => ['--mount',
    `type=volume,source=${name},target=/work,volume-nocopy${readonly ? ',readonly' : ''}`];
  const remove = async id => {
    try { await docker(['rm', '--force', id]); }
    catch (error) { if (!error.stderr?.includes('No such container')) throw error; }
  };
  async function close() {
    await remove(keeper);
    await docker(['volume', 'rm', name]);
  }
  async function run(args, mounts, { seconds = 15, maxBuffer } = {}) {
    const id = `${name}-${randomUUID()}`;
    try {
      return await docker(['run', '--rm', '--name', id, ...limits, ...mounts,
        '--entrypoint=/usr/bin/timeout', image, '--kill-after=1s', `${seconds}s`, ...args],
      { timeout: (seconds + 5) * 1000, maxBuffer });
    } catch (error) {
      if (typeof error.code !== 'number' || error.code === 125) {
        throw new Error('Sandbox container failed to run or exceeded its output limit', { cause: error });
      }
      return { code: error.code, stdout: error.stdout, stderr: error.stderr };
    } finally { await remove(id); }
  }
  try {
    await docker(['image', 'inspect', image, '--format={{.Id}}']);
    await docker(['volume', 'create', '--name', name, '--driver=local', '--opt', 'type=tmpfs',
      '--opt', 'device=tmpfs', '--opt', 'o=size=32m,uid=10001,gid=10001,mode=0700,nosuid,nodev']);
    // Keep the tmpfs mounted until the run and the independent grader finish.
    await docker(['run', '--rm', '--detach', '--name', keeper, ...limits, ...work(),
      '--entrypoint=/bin/sleep', image, '600']);
    const initialized = await run(['cp', '-R', '/fixture/.', '/work/'], [...work(), ...bind(fixture, '/fixture')]);
    if (initialized.code) throw new Error(`Fixture copy failed (${initialized.code}): ${initialized.stderr}`);
  } catch (error) {
    await close().catch(cleanup => { throw new AggregateError([error, cleanup], 'Sandbox setup and cleanup failed'); });
    throw error;
  }
  return {
    async command(command) {
      const r = await run(['/bin/sh', '-c', command], work());
      return { exit_code: r.code ?? 0, stdout: r.stdout, stderr: r.stderr };
    },
    async grade(checker, task) {
      return run(['node', '/grader/check-agent-v2.mjs', task], [...work(true), ...bind(fixture, '/fixture'), ...bind(checker, '/grader/check-agent-v2.mjs')]);
    },
    close,
  };
}
