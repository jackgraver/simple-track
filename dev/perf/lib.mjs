import fs from 'node:fs';
import os from 'node:os';
import { execFileSync } from 'node:child_process';
import { parseArgs } from 'node:util';

export const ORIGIN = 'https://perf.test';

export function args(extra = {}) {
  return parseArgs({
    options: { runs: { type: 'string', default: '3' }, only: { type: 'string', default: '' }, json: { type: 'string' }, ...extra },
  }).values;
}

export function percentile(values, p) {
  const sorted = [...values].sort((a, b) => a - b);
  return sorted[Math.max(0, Math.ceil((p / 100) * sorted.length) - 1)];
}

export function median(values) {
  const sorted = [...values].sort((a, b) => a - b);
  const mid = sorted.length >> 1;
  return sorted.length % 2 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2;
}

/** "median (min-max)" over the runs. */
export function spread(values, digits = 0) {
  const f = (n) => n.toFixed(digits);
  const [low, high] = [f(Math.min(...values)), f(Math.max(...values))];
  return low === high ? low : `${f(median(values))} (${low}-${high})`;
}

export function markdownTable(head, rows) {
  const line = (cells) => `| ${cells.join(' | ')} |`;
  return [line(head), line(head.map(() => '---')), ...rows.map(line)].join('\n');
}

/** What a reader needs to judge whether two baselines are comparable. */
export function printConditions() {
  const git = (...a) => execFileSync('git', a, { encoding: 'utf8' }).trim();
  const dirty = git('status', '--porcelain') ? ' + local changes' : '';
  console.log(`${new Date().toISOString()}  commit ${git('rev-parse', '--short', 'HEAD')}${dirty}`);
  console.log(`load average ${os.loadavg().map((n) => n.toFixed(1)).join(' ')} on ${os.cpus().length} threads (${os.cpus()[0].model})\n`);
}

export function saveJSON(file, data) {
  if (file) fs.writeFileSync(file, JSON.stringify(data, null, 1));
}
