const TAG = /<(\/?)([A-Za-z_][\w:.-]*)[^>]*?(\/?)>|<\?xml[^>]*\?>/g;

export function isBalancedXml(text: string): boolean {
  const open: string[] = [];
  for (const [, closing, name, selfClosing] of text.matchAll(TAG)) {
    if (name === undefined || selfClosing === '/') continue;
    if (closing === '') {
      open.push(name);
      continue;
    }
    if (open.pop() !== name) return false;
  }
  return open.length === 0 && !/[<>]/.test(text.replace(TAG, ''));
}
