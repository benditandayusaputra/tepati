import { createHash, createHmac } from 'node:crypto';

export interface SignableRequest {
  method: string;
  pathWithQuery: string;
  timestamp: string;
  nonce: string;
  clientIp: string;
  body: string | Uint8Array;
}

export function signProxyRequest(secret: string, request: SignableRequest): string {
  const bodyHash = createHash('sha256').update(request.body).digest('hex');
  const canonical = [
    request.method.toUpperCase(),
    request.pathWithQuery,
    request.timestamp,
    request.nonce,
    request.clientIp,
    bodyHash,
  ].join('\n');
  return createHmac('sha256', secret).update(canonical, 'utf8').digest('hex');
}

export function signedPathOf(path: string): string {
  return path.endsWith('?') ? path.slice(0, -1) : path;
}
