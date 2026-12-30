import { spawn, type ChildProcess } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import path from 'node:path';
import { sleep } from './exec';
import { BIN_DIR, CACHE_DIR, LOG_DIR, TZ } from './paths';

export interface Backend {
  url: string;
  port: number;
  logFile: string;
  process: ChildProcess;
  stop(): Promise<void>;
}

export function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.unref();
    srv.on('error', reject);
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address() as net.AddressInfo;
      srv.close(() => resolve(port));
    });
  });
}

/**
 * Env shared by every e2e backend process. Secrets come from global setup (one per run).
 * `databaseUrl` is the app role (what the server queries as); `ownerUrl` the schema owner, used
 * only by the /__e2e reset and seed endpoints.
 */
export function backendEnv(databaseUrl: string, ownerUrl: string, listen: string): NodeJS.ProcessEnv {
  return {
    PATH: process.env.PATH,
    HOME: process.env.HOME,
    TZ,
    APP_ENV: 'development',
    DATABASE_URL: databaseUrl,
    DATABASE_OWNER_URL: ownerUrl,
    LISTEN_ADDR: listen,
    JWT_SECRET: process.env.E2E_JWT_SECRET,
    DEV_AUTH_TOKEN: process.env.E2E_AUTH_TOKEN,
    ALLOW_BYPASS: 'true',
    DEV_AUTH_USER: 'dev',
    CORS_ORIGINS: process.env.E2E_BASE_URL,
    // Login protection is per process; keep it out of the way of the auth specs.
    LOGIN_RATE_LIMIT_MAX_IP: '10000',
    LOGIN_RATE_LIMIT_MAX_USERNAME: '10000',
    LOGIN_SPRAY_MAX_USERNAMES: '10000',
    // One browser per backend; the production pool (10 warm, 20 max) times every worker of every
    // run on the machine would use up the shared Postgres' max_connections.
    DB_MIN_CONNS: '2',
    DB_MAX_OPEN_CONNS: '10',
    E2E_EXIT_WITH_PARENT: '1',
  };
}

/**
 * Start the e2e server binary against `databaseUrl`; resolves once /health is 200. The server picks
 * its own port and we read it from its log. Picking a free one here first let two workers get the same
 * port, and the loser then passed its health check against the other worker's backend and database.
 */
export async function startBackend(
  name: string,
  databaseUrl: string,
  ownerUrl: string,
  extraEnv: NodeJS.ProcessEnv = {},
): Promise<Backend> {
  fs.mkdirSync(LOG_DIR, { recursive: true });
  const logFile = path.join(LOG_DIR, `${name}.log`);
  const out = fs.openSync(logFile, 'w');
  const child = spawn(path.join(BIN_DIR, 'server'), [], {
    cwd: CACHE_DIR, // no .env here: everything comes from the env below
    env: { ...backendEnv(databaseUrl, ownerUrl, '127.0.0.1:0'), ...extraEnv },
    // stdin is never written to. The kernel closes it when this process dies, however that
    // happens, and the server exits on that (E2E_EXIT_WITH_PARENT).
    stdio: ['pipe', out, out],
  });
  fs.closeSync(out);
  let exited = false;
  child.on('exit', () => (exited = true));
  const deadline = Date.now() + 20_000;
  while (!exited && Date.now() < deadline) {
    const port = listeningPort(logFile);
    if (port && (await healthy(port))) {
      return {
        url: `http://127.0.0.1:${port}`,
        port,
        logFile,
        process: child,
        stop: () =>
          new Promise<void>((resolve) => {
            if (exited) return resolve();
            child.once('exit', () => resolve());
            child.kill('SIGTERM');
            setTimeout(() => child.kill('SIGKILL'), 3000).unref();
          }),
      };
    }
    await sleep(25);
  }
  child.kill('SIGKILL');
  throw new Error(`backend ${name} did not become healthy:\n${fs.readFileSync(logFile, 'utf8').slice(-3000)}`);
}

/** The port in the server's "server listening" log line (backend/cmd/server/serve.go), once it's there. */
function listeningPort(logFile: string): number | undefined {
  const m = /event=server\.listening addr=127\.0\.0\.1:(\d+)\n/.exec(fs.readFileSync(logFile, 'utf8'));
  return m ? Number(m[1]) : undefined;
}

async function healthy(port: number): Promise<boolean> {
  try {
    return (await fetch(`http://127.0.0.1:${port}/health`)).ok;
  } catch {
    return false;
  }
}
