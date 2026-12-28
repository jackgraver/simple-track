import http from 'node:http';
import type net from 'node:net';
import zlib from 'node:zlib';

/**
 * Fake upstream for the media lookup sources (AniList, later TMDB / Open Library / iTunes). One per
 * worker; the worker's backend is pointed at it with LOOKUP_*_URL (backend/internal/core/media).
 * The real backend code runs (GraphQL request, parsing, error mapping); only the third party is
 * replaced, so "AniList is down" is produced by making this server fail, not by faking a response.
 * It also plays a restaurant's website at `/bistro` for the cover lookup (the e2e build may fetch
 * from localhost).
 */
export interface AniListMedia {
  id: number;
  type?: 'ANIME' | 'MANGA';
  title: string;
  year?: number;
  studio?: string;
  episodes?: number;
  genres?: string[];
  description?: string;
}

export interface UpstreamRequest {
  source: 'anilist';
  body: { query: string; variables: Record<string, unknown> };
}

export class Upstream {
  private catalog: AniListMedia[] = [];
  private failures: { status: number; times: number }[] = [];
  readonly requests: UpstreamRequest[] = [];

  constructor(
    private server: http.Server,
    readonly url: string,
  ) {}

  /** Replace the AniList catalogue (matched by case-insensitive substring of the title). */
  setAniList(items: AniListMedia[]) {
    this.catalog = items;
  }

  /** Make the next `times` AniList requests answer with `status` (e.g. 500, 429). */
  failAniList(status = 500, times = 1) {
    this.failures.push({ status, times });
  }

  /** Back to an empty catalogue, no failures, no recorded requests. Run before every test. */
  reset() {
    this.catalog = [];
    this.failures = [];
    this.requests.length = 0;
  }

  async stop() {
    this.server.closeAllConnections();
    await new Promise<void>((r) => this.server.close(() => r()));
  }

  handle(req: http.IncomingMessage, res: http.ServerResponse, raw: string) {
    const json = (status: number, body: unknown) => {
      res.writeHead(status, { 'content-type': 'application/json' });
      res.end(JSON.stringify(body));
    };
    // Searching every type at once also asks Open Library and iTunes: they have no catalogue here.
    const path = new URL(req.url ?? '/', 'http://x').pathname;
    if (req.method === 'GET' && path === '/openlibrary/search.json') return json(200, { docs: [] });
    if (req.method === 'GET' && path === '/itunes/search') return json(200, { results: [] });
    if (req.method === 'GET' && path === '/bistro') {
      res.writeHead(200, { 'content-type': 'text/html' });
      return res.end('<meta property="og:site_name" content="Test Bistro"><meta property="og:image" content="/bistro/room.png"><img src="/bistro/dish.png">');
    }
    if (req.method === 'GET' && (path === '/bistro/room.png' || path === '/bistro/dish.png')) {
      res.writeHead(200, { 'content-type': 'image/png' });
      return res.end(gradientPng(path.includes('room') ? 40 : 200));
    }
    if (req.method !== 'POST' || req.url !== '/anilist') return json(404, { error: 'not faked' });
    const body = JSON.parse(raw);
    this.requests.push({ source: 'anilist', body });
    const fail = this.failures[0];
    if (fail) {
      if (--fail.times <= 0) this.failures.shift();
      return json(fail.status, { errors: [{ message: 'fake upstream failure', status: fail.status }] });
    }
    const vars = body.variables ?? {};
    if (typeof vars.id === 'number') {
      const m = this.catalog.find((c) => c.id === vars.id);
      return m ? json(200, { data: { Media: toGraph(m) } }) : json(200, { data: { Media: null } });
    }
    const q = String(vars.search ?? '').toLowerCase();
    const type = vars.type === 'MANGA' ? 'MANGA' : 'ANIME';
    const media = this.catalog
      .filter((c) => (c.type ?? 'ANIME') === type && c.title.toLowerCase().includes(q))
      .map(toGraph);
    json(200, { data: { Page: { media } } });
  }
}

function toGraph(m: AniListMedia) {
  return {
    id: m.id,
    type: m.type ?? 'ANIME',
    format: 'TV',
    title: { romaji: m.title, english: m.title },
    startDate: { year: m.year ?? null },
    coverImage: { extraLarge: '', large: '' },
    description: m.description ?? '',
    genres: m.genres ?? [],
    episodes: m.episodes ?? null,
    chapters: null,
    volumes: null,
    studios: { nodes: m.studio ? [{ name: m.studio }] : [] },
    staff: { edges: [], nodes: [] },
  };
}

/** A 200x200 PNG that reads as a photo (no plain border or transparency). */
function gradientPng(blue: number): Buffer {
  const size = 200;
  const raw = Buffer.alloc(size * (size * 3 + 1));
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) raw.set([x, y, blue], y * (size * 3 + 1) + 1 + x * 3);
  }
  const chunk = (type: string, data: Buffer) => {
    const body = Buffer.concat([Buffer.from(type), data]);
    const out = Buffer.alloc(body.length + 8);
    out.writeUInt32BE(data.length, 0);
    body.copy(out, 4);
    out.writeUInt32BE(zlib.crc32(body), body.length + 4);
    return out;
  };
  const header = Buffer.alloc(13);
  header.writeUInt32BE(size, 0);
  header.writeUInt32BE(size, 4);
  header.set([8, 2], 8);
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk('IHDR', header),
    chunk('IDAT', zlib.deflateSync(raw)),
    chunk('IEND', Buffer.alloc(0)),
  ]);
}

export async function startUpstream(): Promise<Upstream> {
  let up!: Upstream;
  const server = http.createServer((req, res) => {
    let raw = '';
    req.on('data', (c) => (raw += c));
    req.on('end', () => up.handle(req, res, raw));
  });
  await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
  const { port } = server.address() as net.AddressInfo;
  up = new Upstream(server, `http://127.0.0.1:${port}`);
  return up;
}
