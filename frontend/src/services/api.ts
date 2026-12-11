const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1';

// In-memory CSRF token fallback for cross-origin deployments (e.g. Vercel -> Render),
// where document.cookie cannot inspect cookies belonging to the API origin.
let memoryCsrfToken = '';

export function clearCsrfToken(): void {
  memoryCsrfToken = '';
}

function getCookie(name: string): string {
  const match = document.cookie.match(new RegExp('(^| )' + name + '=([^;]+)'));
  return match ? decodeURIComponent(match[2]) : '';
}

export class ApiError extends Error {
  status: number;
  code: string;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

export async function apiRequest<T>(path: string, options: RequestInit = {}): Promise<T> {
  const method = (options.method || 'GET').toUpperCase();
  const headers = new Headers(options.headers || {});
  if (!(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (method !== 'GET' && method !== 'HEAD') {
    const csrf = getCookie('tylo_csrf') || memoryCsrfToken;
    if (csrf) {
      headers.set('X-CSRF-Token', csrf);
    }
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
    credentials: 'include',
  });

  const headerCsrf = res.headers.get('X-CSRF-Token');
  if (headerCsrf) {
    memoryCsrfToken = headerCsrf;
  }

  const body = await res.json().catch(() => ({}));
  if (body && typeof body === 'object' && body.data && typeof body.data.csrf_token === 'string' && body.data.csrf_token) {
    memoryCsrfToken = body.data.csrf_token;
  }
  if (!res.ok || body.success === false) {
    const code = body?.error?.code || 'REQUEST_FAILED';
    const message = body?.error?.message || `Request failed with status ${res.status}`;
    throw new ApiError(res.status, code, message);
  }
  return body.data as T;
}

export function apiDownloadUrl(path: string): string {
  return `${API_BASE}${path}`;
}
