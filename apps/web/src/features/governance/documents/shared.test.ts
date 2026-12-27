import { QueryClient } from '@tanstack/react-query';
import { describe, expect, it } from 'vitest';

import { getGetDocumentQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { LibraryDocumentDetail } from '@/api/gen/model';

import { storeDocument } from './shared';

describe('storeDocument', () => {
  it('keeps the answer of a change when a read that started before it lands after it', async () => {
    const queryClient = new QueryClient();
    const at = (revision: number) => ({ data: { id: 'd', card: { revision } } as LibraryDocumentDetail });
    const queryKey = getGetDocumentQueryKey('a', 'd');
    queryClient.setQueryData(queryKey, at(1));
    let answer = () => {};
    const read = queryClient.fetchQuery({ queryKey, queryFn: () => new Promise((resolve) => (answer = () => resolve(at(1)))) });
    storeDocument(queryClient, 'a', at(2));
    answer();
    await read.catch(() => {});
    expect(queryClient.getQueryData(queryKey)).toEqual(at(2));
  });
});
