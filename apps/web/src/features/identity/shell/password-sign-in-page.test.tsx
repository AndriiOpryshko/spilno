import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { PasswordSignInPage } from './password-sign-in-page';

function open(response: Response) {
  const fetchMock = vi.fn().mockResolvedValue(response);
  vi.stubGlobal('fetch', fetchMock);
  const onSignedIn = vi.fn();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PasswordSignInPage onSignedIn={onSignedIn} />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText('Логін'), { target: { value: 'operator@example.test' } });
  fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'test-password' } });
  fireEvent.click(screen.getByRole('button', { name: 'Увійти' }));
  return { fetchMock, onSignedIn };
}

const problem = (status: number) =>
  new Response(JSON.stringify({ type: 'about:blank', title: 'x', status }), { status, headers: { 'Content-Type': 'application/problem+json' } });

afterEach(() => vi.unstubAllGlobals());

describe('PasswordSignInPage', () => {
  it('sends the login and the password in the body and reports the sign-in', async () => {
    const { fetchMock, onSignedIn } = open(new Response(null, { status: 204 }));
    await waitFor(() => expect(onSignedIn).toHaveBeenCalledOnce());
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/identity/sign-in/password');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body as string)).toEqual({ login: 'operator@example.test', password: 'test-password' });
  });

  it.each([
    [401, 'Неправильний логін або пароль'],
    [501, 'Вхід за паролем не налаштовано на сервері'],
    [500, 'Не вдалося виконати запит'],
  ])('explains a %i and stays on the form', async (status, text) => {
    const { onSignedIn } = open(problem(status));
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(onSignedIn).not.toHaveBeenCalled();
  });
});
