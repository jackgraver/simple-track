import os from 'node:os';

function cpuTimes(): { busy: number; idle: number } {
  let busy = 0;
  let idle = 0;
  for (const { times } of os.cpus()) {
    busy += times.user + times.nice + times.sys + times.irq;
    idle += times.idle;
  }
  return { busy, idle };
}

/** Average and peak (1s samples) machine CPU use, plus load averages, for the duration of a run. */
export function startLoadMeter(): () => string {
  const start = cpuTimes();
  const startedAt = Date.now();
  let prev = start;
  let peak = 0;
  const sample = () => {
    const now = cpuTimes();
    const total = now.busy + now.idle - (prev.busy + prev.idle);
    if (total > 0) peak = Math.max(peak, (now.busy - prev.busy) / total);
    prev = now;
  };
  const timer = setInterval(sample, 1_000);
  timer.unref();
  return () => {
    clearInterval(timer);
    const end = cpuTimes();
    const total = end.busy + end.idle - (start.busy + start.idle);
    const avg = total > 0 ? (end.busy - start.busy) / total : 0;
    peak = Math.max(peak, avg);
    const load = os.loadavg().map((v) => v.toFixed(2)).join(' ');
    const secs = ((Date.now() - startedAt) / 1_000).toFixed(1);
    return (
      `e2e: machine load over ${secs}s: cpu ${Math.round(avg * 100)}% avg, ${Math.round(peak * 100)}% peak ` +
      `of ${os.availableParallelism()} cores; load avg ${load}`
    );
  };
}
