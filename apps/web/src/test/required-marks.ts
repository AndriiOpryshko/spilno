// The asterisks of `Label required`, and the labels of the controls that say they are required.
export const starsIn = (element: Element) => element.querySelectorAll('span[aria-hidden]').length;
export const markedIn = (element: Element) => Array.from(element.querySelectorAll('[aria-required="true"]'), (c) => (c as HTMLInputElement).labels?.[0]?.textContent);
