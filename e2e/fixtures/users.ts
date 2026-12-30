import { request as pwRequest, type Browser, type BrowserContext, type BrowserContextOptions, type Page } from '@playwright/test';
import { Api } from './api';

/** A signed-in account besides the dev user: its own API client and browser page. */
export interface User {
  id: number;
  username: string;
  api: Api;
  page: Page;
}

export const USER_PASSWORD = 'e2e-second-user-password';

/**
 * Creates more accounts for tests about several people (sharing). Each one goes through the real
 * admin flow: the dev user (an admin) creates it, its setup link sets the password, and the session
 * cookie that answers is what its `api` and `page` use. The page is guarded like the main one.
 */
export class Users {
  private readonly contexts: BrowserContext[] = [];
  private readonly requests: Awaited<ReturnType<typeof pwRequest.newContext>>[] = [];

  constructor(
    private readonly admin: Api,
    private readonly backendUrl: string,
    private readonly browser: Browser,
    private readonly contextOptions: BrowserContextOptions,
    private readonly prepare: (context: BrowserContext, authToken: string) => Promise<void>,
    private readonly preparePage: (page: Page) => Promise<void>,
  ) {}

  async create(username: string): Promise<User> {
    const { link } = await this.admin.post<{ link: { path: string } }>('/admin/users', { username });
    const token = link.path.split('/').pop()!;
    const setup = await pwRequest.newContext();
    this.requests.push(setup);
    const r = await setup.post(`${this.backendUrl}/auth/setup`, { data: { token, password: USER_PASSWORD } });
    if (!r.ok()) throw new Error(`POST /auth/setup for ${username}: ${r.status()} ${await r.text()}`);
    const authToken = (await setup.storageState()).cookies.find((c) => c.name === 'auth_token')?.value;
    if (!authToken) throw new Error(`POST /auth/setup for ${username} set no auth cookie`);

    const apiCtx = await pwRequest.newContext({ extraHTTPHeaders: { cookie: `auth_token=${authToken}` } });
    this.requests.push(apiCtx);
    const api = new Api(apiCtx, this.backendUrl);
    const context = await this.browser.newContext(this.contextOptions);
    this.contexts.push(context);
    await this.prepare(context, authToken);
    const page = await context.newPage();
    await this.preparePage(page);
    return { id: await api.myId(), username, api, page };
  }

  async dispose(): Promise<void> {
    await Promise.all([...this.contexts.map((c) => c.close()), ...this.requests.map((r) => r.dispose())]);
  }
}
