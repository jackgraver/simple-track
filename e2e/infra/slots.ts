import os from 'node:os';
import { Client } from 'pg';
import { sleep } from './exec';
import { pgUrl } from './postgres';

/**
 * Machine-wide budget of Playwright workers, shared by every run on the e2e Postgres (all
 * checkouts, `dev e2e` and CI alike). Each worker is a browser, a backend and a database, so
 * overlapping runs beyond this starve each other into timeouts.
 */
const MACHINE_WORKERS = Math.max(6, Math.floor(os.availableParallelism() / 2));

/**
 * Runs this small don't queue behind the big ones. A merge takes the whole budget, and one spec
 * would otherwise wait for all of it. They get a few slots of their own on top of the budget.
 */
const SMALL_RUN = 2;
const SMALL_SLOTS = 4;

// Advisory lock keys (class, id), all taken in the `postgres` database.
const QUEUE_CLASS = 0x653265; // "e2e"
const SLOT_CLASS = QUEUE_CLASS + 1;
const SMALL_QUEUE_CLASS = QUEUE_CLASS + 2;
const SMALL_SLOT_CLASS = QUEUE_CLASS + 3;

interface Lane {
  queue: number;
  slot: number;
  size: number;
}

const BIG_LANE: Lane = { queue: QUEUE_CLASS, slot: SLOT_CLASS, size: MACHINE_WORKERS };
const SMALL_LANE: Lane = { queue: SMALL_QUEUE_CLASS, slot: SMALL_SLOT_CLASS, size: SMALL_SLOTS };

/**
 * Wait until `workers` slots of the budget are free and take them. Returns the release function.
 *
 * Slots are session-level advisory locks: Postgres frees them when the connection closes, so a
 * killed run can't leave any behind. Only the holder of the queue lock collects slots, which keeps
 * runs in arrival order and stops two of them deadlocking on half the slots each.
 */
export async function takeWorkerSlots(port: number, workers: number): Promise<() => Promise<void>> {
  const lane = workers <= SMALL_RUN ? SMALL_LANE : BIG_LANE;
  const want = Math.min(workers, lane.size);
  const c = new Client({ connectionString: pgUrl(port, 'postgres'), application_name: 'e2e-slots' });
  // Losing the container (`npm run down`) fails the tests themselves; don't crash the runner here.
  c.on('error', (e) => console.error(`e2e: lost the worker slots: ${e.message}`));
  await c.connect();

  const start = Date.now();
  const notice = () =>
    console.log(`e2e: waiting for other e2e runs on this machine (${Math.round((Date.now() - start) / 1000)}s)`);
  const first = setTimeout(notice, 1_000);
  const repeat = setInterval(notice, 30_000);
  try {
    await c.query('SELECT pg_advisory_lock($1, 0)', [lane.queue]);
    let held = 0;
    const free = new Set(Array.from({ length: lane.size }, (_, i) => i));
    while (held < want) {
      for (const slot of [...free]) {
        if (held === want) break;
        const r = await c.query('SELECT pg_try_advisory_lock($1, $2) AS ok', [lane.slot, slot]);
        if (!r.rows[0].ok) continue;
        free.delete(slot);
        held++;
      }
      if (held < want) await sleep(250);
    }
    await c.query('SELECT pg_advisory_unlock($1, 0)', [lane.queue]);
  } catch (e) {
    await c.end().catch(() => {});
    throw e;
  } finally {
    clearTimeout(first);
    clearInterval(repeat);
  }
  return () => c.end();
}

export interface QuietSlots {
  release: () => Promise<void>;
  held: () => boolean;
}

/**
 * Quiet benchmark mode: hold every slot in both lanes for the run, so no other e2e run can share
 * the machine. `holdMs` caps how long acquiring and holding may take together; on expiry the
 * slots are released and the run continues without them. Closing the connection releases them.
 */
export async function takeQuietSlots(port: number, holdMs: number): Promise<QuietSlots> {
  const c = new Client({ connectionString: pgUrl(port, 'postgres'), application_name: 'e2e-slots' });
  let held = false;
  let released = false;
  let timer: NodeJS.Timeout | undefined;
  const stopTimer = () => {
    if (!timer) return;
    clearTimeout(timer);
    timer = undefined;
  };
  c.on('error', (e) => {
    held = false;
    stopTimer();
    console.error(`e2e: lost the worker slots: ${e.message}`);
  });
  c.on('end', () => {
    held = false;
    stopTimer();
  });
  await c.connect();
  const release = async () => {
    held = false;
    stopTimer();
    if (released) return;
    released = true;
    await c.end().catch(() => {});
  };
  const deadline = Date.now() + holdMs;
  const start = Date.now();
  const notice = () =>
    console.log(`e2e: quiet mode waiting for every e2e slot (${Math.round((Date.now() - start) / 1000)}s)`);
  const first = setTimeout(notice, 1_000);
  const repeat = setInterval(notice, 30_000);
  const timedOut = async () => {
    await release();
    throw new Error(`e2e: quiet mode could not take every e2e slot within ${Math.round(holdMs / 1000)}s`);
  };
  try {
    for (const lane of [BIG_LANE, SMALL_LANE]) {
      for (;;) {
        const r = await c.query('SELECT pg_try_advisory_lock($1, 0) AS ok', [lane.queue]);
        if (r.rows[0].ok) break;
        if (Date.now() >= deadline) await timedOut();
        await sleep(250);
      }
      const free = new Set(Array.from({ length: lane.size }, (_, i) => i));
      while (free.size) {
        for (const slot of [...free]) {
          const r = await c.query('SELECT pg_try_advisory_lock($1, $2) AS ok', [lane.slot, slot]);
          if (r.rows[0].ok) free.delete(slot);
        }
        if (free.size) {
          if (Date.now() >= deadline) await timedOut();
          await sleep(250);
        }
      }
      await c.query('SELECT pg_advisory_unlock($1, 0)', [lane.queue]);
    }
  } catch (e) {
    await release();
    throw e;
  } finally {
    clearTimeout(first);
    clearInterval(repeat);
  }
  const remaining = deadline - Date.now();
  if (remaining <= 0) await timedOut();
  held = true;
  timer = setTimeout(() => {
    console.error(`e2e: quiet mode reached its ${Math.round(holdMs / 1000)}s hold limit; releasing the e2e slots`);
    void release();
  }, remaining);
  timer.unref();
  return { release, held: () => held };
}
