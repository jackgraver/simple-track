// Production build sizes: what every page loads, the largest chunks, and which npm packages fill
// them. Needs no running stack. `--check` (j-cicd) only fails when every page's JS is over the budget.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import zlib from 'node:zlib';
import { execFileSync } from 'node:child_process';
import { SourceMap } from 'node:module';
import { markdownTable, printConditions } from './lib.mjs';

// JS every page loads, gzip. It doubled in five weeks unnoticed (simple-track-204), so growth has to be a
// decision: look for what joined the shared chunks first, and raise this only if every page needs it.
const BUDGET_KB = 220;

const check = process.argv.includes('--check');
const frontend = new URL('../../frontend/', import.meta.url).pathname;
const out = fs.mkdtempSync(path.join(os.tmpdir(), 'st-bundle-'));
try {
  execFileSync('npx', ['vite', 'build', '--outDir', out, '--emptyOutDir', '--sourcemap', 'hidden', '--logLevel', 'error'], { cwd: frontend, stdio: 'inherit' });
  report();
} finally {
  fs.rmSync(out, { recursive: true, force: true });
}

function report() {
  const kb = (n) => (n / 1024).toFixed(1);
  const read = (file) => {
    const code = fs.readFileSync(path.join(out, file));
    return { file, code, raw: code.length, gz: zlib.gzipSync(code).length };
  };
  const total = (chunks) => `${kb(chunks.reduce((n, c) => n + c.raw, 0))} KB raw, ${kb(chunks.reduce((n, c) => n + c.gz, 0))} KB gzip (${chunks.length} files)`;

  const html = fs.readFileSync(path.join(out, 'index.html'), 'utf8');
  const entry = new Set([...html.matchAll(/(?:src|href)="\/(assets\/[^"]+\.(?:js|css))"/g)].map((m) => m[1]));
  const files = fs.readdirSync(path.join(out, 'assets')).map((f) => `assets/${f}`);
  const js = files.filter((f) => f.endsWith('.js')).map(read).sort((a, b) => b.gz - a.gz);
  const css = files.filter((f) => f.endsWith('.css')).map(read);

  const everyPage = js.filter((c) => entry.has(c.file));
  if (check) {
    const size = everyPage.reduce((n, c) => n + c.gz, 0) / 1024;
    console.log(`JS every page loads: ${total(everyPage)}, budget ${BUDGET_KB} KB gzip`);
    if (size <= BUDGET_KB) return;
    console.error('Over budget. `./bin/dev perf:bundle` shows what fills each chunk; the budget is in dev/perf/bundle.mjs.');
    process.exitCode = 1;
    return;
  }

  printConditions();
  console.log(`JS every page loads: ${total(everyPage)}`);
  console.log(`All JS:              ${total(js)}`);
  console.log(`All CSS:             ${total(css)}\n`);
  console.log(markdownTable(['Chunk', 'raw KB', 'gzip KB', 'every page', 'largest parts (raw KB)'], js.slice(0, 15).map((c) => [
    path.basename(c.file), kb(c.raw), kb(c.gz), entry.has(c.file) ? 'yes' : '',
    packages(c).slice(0, 5).map(([name, bytes]) => `${name} ${kb(bytes)}`).join(', '),
  ])));
}

/** Bytes of a chunk's minified code per npm package (app code by its src/ folder), largest first. */
function packages({ file, code }) {
  const map = new SourceMap(JSON.parse(fs.readFileSync(path.join(out, `${file}.map`), 'utf8')));
  const bytes = new Map();
  code.toString('utf8').split('\n').forEach((line, row) => {
    for (let column = 0; column < line.length; column++) {
      const name = owner(map.findEntry(row, column).originalSource);
      bytes.set(name, (bytes.get(name) ?? 0) + 1);
    }
  });
  return [...bytes].sort((a, b) => b[1] - a[1]);
}

function owner(source) {
  if (!source) return '(glue)';
  const pkg = source.split('node_modules/').at(-1);
  if (pkg !== source) return pkg.split('/').slice(0, pkg.startsWith('@') ? 2 : 1).join('/');
  return source.match(/src\/[^/]+(\/[^/]+)?/)?.[0] ?? '(other)';
}
