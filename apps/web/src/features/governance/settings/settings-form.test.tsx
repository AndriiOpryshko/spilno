import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getGetAssociationSettingsQueryKey, getGetAssociationSettingsUrl } from '@/api/gen/endpoints/governance/governance';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { SettingsForm } from './settings-form';

const id = '00000000-0000-7000-8000-000000000001';
const t = uk.settings;
const [inPerson, online] = t.options.meeting_form;
const [headOnly, chairAndSecretary] = t.options.signers;

const saved = {
  id: '00000000-0000-7000-8000-000000000a01',
  meeting_form: inPerson,
  signers: chairAndSecretary,
  register_start_number: 31,
  next_number: 31,
  created_by_member_id: '00000000-0000-7000-8000-00000000b001',
  created_at: '2026-10-20T09:00:00Z',
};

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, errors?: { pointer: string; detail: string }[], detail = 'server text') =>
  json(status, { type: 'about:blank', title: 'Server title', status, ...(code ? { code } : {}), detail, errors });

let read: () => Response;
let write: () => Response;
let bodies: unknown[];
let client: QueryClient;
// How long a read takes; a re-read over a network is not instant.
let delay: number;

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const path = new URL(String(input), 'http://localhost').pathname;
  if (path.endsWith('/identity/memberships')) return Promise.resolve(json(200, membershipsOf(id)));
  if (path !== getGetAssociationSettingsUrl(id)) return Promise.resolve(json(404, {}));
  if (init?.method === 'PUT') {
    bodies.push(JSON.parse(String(init.body)));
    return Promise.resolve(write());
  }
  const response = read();
  return new Promise<Response>((resolve) => setTimeout(() => resolve(response), delay));
}

function open() {
  const root = createRootRoute();
  const page = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const router = createRouter({
    routeTree: root.addChildren([page('/', () => <SettingsForm associationId={id} />), page('/sign-in', () => null), page('/no-access', () => null)]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const meetingForm = () => screen.findByLabelText(t.meetingForm);
const number = () => screen.getByLabelText(t.registerStart);
const save = () => fireEvent.click(screen.getByRole('button', { name: t.save }));
const type = (el: HTMLElement, value: string) => fireEvent.change(el, { target: { value } });

beforeEach(() => {
  bodies = [];
  delay = 0;
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  read = () => json(200, saved);
  write = () => json(200, saved);
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('SettingsForm (T37a B1)', () => {
  it('fills the form from the saved settings and saves the changes', async () => {
    write = () => json(200, { ...saved, meeting_form: online });
    open();
    expect(await meetingForm()).toHaveValue(inPerson);
    expect(screen.getByLabelText(t.signers)).toHaveValue(saved.signers);
    expect(number()).toHaveValue(31);
    expect(number()).not.toHaveAttribute('readonly');

    type(await meetingForm(), online);
    save();

    expect(await screen.findByText(t.saved)).toBeInTheDocument();
    expect(bodies).toEqual([{ meeting_form: online, signers: saved.signers, register_start_number: 31 }]);
  });

  it('takes governance.settings_missing on the read as an empty form', async () => {
    read = () => problem(409, 'governance.settings_missing', [{ pointer: '/signers', detail: 'required' }]);
    open();
    expect(await meetingForm()).toHaveValue('');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('names every 422 field next to its input at once', async () => {
    write = () =>
      problem(422, 'governance.settings_invalid', [
        { pointer: '/meeting_form', detail: 'required' },
        { pointer: '/signers', detail: 'required' },
        { pointer: '/register_start_number', detail: 'required' },
      ]);
    open();
    await meetingForm();
    save();

    for (const name of ['meeting_form', 'signers', 'register_start_number']) {
      expect(await screen.findByText(t.fieldErrors[name]!)).toBeInTheDocument();
    }
    expect(screen.getByLabelText(t.signers)).toHaveAttribute('aria-invalid', 'true');
    expect(screen.queryByText(/server text|required/)).toBeNull();
  });

  it('shows a pointer of no field at the top, from the validator that sends no code', async () => {
    write = () => problem(422, undefined, [{ pointer: '/other', detail: 'unexpected' }]);
    open();
    await meetingForm();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusedFields('other'));
  });

  it('explains governance.register_start_locked and makes the number read-only with the saved value', async () => {
    write = () => problem(409, 'governance.register_start_locked');
    open();
    await meetingForm();
    type(number(), '40');
    save();

    expect(await screen.findByRole('alert')).toHaveTextContent(t.locked);
    await waitFor(() => expect(number()).toHaveAttribute('readonly'));
    expect(number()).toHaveValue(31);
  });

  it('has the number read-only from the start once a number was issued', async () => {
    read = () => json(200, { ...saved, next_number: 32 });
    open();
    await meetingForm();
    expect(number()).toHaveAttribute('readonly');
    expect(screen.getByText(t.locked)).toBeInTheDocument();
  });

  it('shows the reason of a вимкнене ОСББ on a write', async () => {
    write = () => problem(403, 'identity.association_disabled', undefined, 'борг');
    open();
    await meetingForm();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.association.disabled('борг'));
  });

  it('shows the reason of a вимкнене ОСББ on the read, without a form', async () => {
    read = () => problem(403, 'identity.association_disabled', undefined, 'борг');
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.association.disabled('борг'));
    expect(screen.queryByLabelText(t.meetingForm)).toBeNull();
  });

  for (const [status, code, path] of [
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ] as const) {
    it(`leads ${status} to ${path} on the read`, async () => {
      read = () => problem(status, code);
      const router = open();
      await waitFor(() => expect(router.state.location.pathname).toBe(path));
    });

    it(`leads ${status} to ${path} on a write`, async () => {
      write = () => problem(status, code);
      const router = open();
      await meetingForm();
      save();
      await waitFor(() => expect(router.state.location.pathname).toBe(path));
    });
  }

  it('says notFound for a 404, on the read and on a write', async () => {
    read = () => problem(404, 'governance.not_found');
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.notFound);
    cleanup();

    read = () => json(200, saved);
    write = () => problem(404, 'governance.not_found');
    open();
    await meetingForm();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.notFound);
  });

  it('offers a retry for any other failed read and a generic text for a failed write', async () => {
    read = () => problem(500);
    open();
    expect(await screen.findByRole('button', { name: uk.association.retry })).toBeInTheDocument();
    cleanup();

    read = () => json(200, saved);
    write = () => problem(500);
    open();
    await meetingForm();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.failed);
  });
});

describe('choices and hints', () => {
  it('offers ready answers and explains every field', async () => {
    read = () => problem(409, 'governance.settings_missing');
    open();
    const select = await meetingForm();
    expect([...(select as HTMLSelectElement).options].map((o) => o.text)).toEqual([t.choose, ...t.options.meeting_form, t.other]);
    expect(select).toHaveAccessibleDescription(t.hints.meeting_form);
    expect(screen.getByLabelText(t.signers)).toHaveAccessibleDescription(t.hints.signers);
    expect(number()).toHaveAccessibleDescription(t.hints.register_start_number);
    expect(screen.queryByLabelText(t.ownText(t.meetingForm))).toBeNull();
  });

  it('takes an own text and saves it', async () => {
    open();
    type(await meetingForm(), 'other');
    const own = screen.getByLabelText(t.ownText(t.meetingForm));
    expect(own).toHaveValue('');
    type(own, 'Письмове опитування');
    save();
    await waitFor(() => expect(bodies).toEqual([{ meeting_form: 'Письмове опитування', signers: chairAndSecretary, register_start_number: 31 }]));
  });

  it('keeps the own text field open while the text typed equals a ready answer', async () => {
    open();
    type(await meetingForm(), 'other');
    type(screen.getByLabelText(t.ownText(t.meetingForm)), inPerson);
    expect(screen.getByLabelText(t.ownText(t.meetingForm))).toHaveValue(inPerson);
  });

  it('shows a saved text that is not on the list as an own one', async () => {
    read = () => json(200, { ...saved, signers: 'Голова Test User' });
    open();
    await meetingForm();
    expect(screen.getByLabelText(t.signers)).toHaveValue('other');
    const own = screen.getByLabelText(t.ownText(t.signers));
    expect(own).toHaveValue('Голова Test User');
    // Clearing it to type another one keeps the field.
    type(own, '');
    expect(screen.getByLabelText(t.ownText(t.signers))).toBe(own);
  });
});

describe('a re-read behind the form (review T37a)', () => {
  const settle = () => new Promise((resolve) => setTimeout(resolve, 100));

  it.each([
    ['nothing is saved yet', () => problem(409, 'governance.settings_missing')],
    ['the server fails', () => problem(500)],
  ])('keeps the empty form and what was typed while %s', async (_, answer) => {
    read = () => problem(409, 'governance.settings_missing');
    open();
    type(await meetingForm(), inPerson);
    read = answer;
    delay = 50;

    const done = client.refetchQueries();
    await new Promise((resolve) => setTimeout(resolve, 10));
    expect(screen.getByLabelText(t.meetingForm)).toHaveValue(inPerson);
    await done;
    await settle();
    expect(screen.getByLabelText(t.meetingForm)).toHaveValue(inPerson);
  });

  it('brings the fresh values into the untouched fields of a cached form and saves them', async () => {
    client.setQueryData(getGetAssociationSettingsQueryKey(id), { data: saved, status: 200, headers: new Headers() });
    read = () => json(200, { ...saved, meeting_form: online, register_start_number: 40, next_number: 40 });
    delay = 50;
    open();
    type(await screen.findByLabelText(t.signers), headOnly);
    expect(await meetingForm()).toHaveValue(inPerson);

    await waitFor(() => expect(screen.getByLabelText(t.meetingForm)).toHaveValue(online));
    expect(number()).toHaveValue(40);
    expect(screen.getByLabelText(t.signers)).toHaveValue(headOnly);
    save();
    await waitFor(() => expect(bodies).toEqual([{ meeting_form: online, signers: headOnly, register_start_number: 40 }]));
  });
});
