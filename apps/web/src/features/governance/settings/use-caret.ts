// Putting a variable or a table into the text a person was last typing in.
import { useRef } from 'react';

type Change = (text: string, from: number, to: number) => { text: string; cursor: number };

export function useCaret<K extends string>(fallback: K, textOf: (key: K) => string, setText: (key: K, text: string) => void) {
  const areas = useRef(new Map<K, HTMLTextAreaElement | HTMLInputElement>());
  const last = useRef<K | null>(null);

  // At the caret, else at the end of the fallback; the caret then stands after what was put in.
  const put = (change: Change) => {
    const key = last.current ?? fallback;
    const element = areas.current.get(key)!;
    const text = textOf(key);
    const from = last.current ? element.selectionStart! : text.length;
    const next = change(text, from, last.current ? element.selectionEnd! : from);
    setText(key, next.text);
    requestAnimationFrame(() => {
      element.focus();
      element.setSelectionRange(next.cursor, next.cursor);
    });
  };

  return {
    // For the textarea or input of `key`.
    bind: (key: K) => ({
      ref: (element: HTMLTextAreaElement | HTMLInputElement | null) => {
        if (element) areas.current.set(key, element);
      },
      onFocus: () => {
        last.current = key;
      },
    }),
    put,
    insert: (words: string) => put((text, from, to) => ({ text: text.slice(0, from) + words + text.slice(to), cursor: from + words.length })),
  };
}
