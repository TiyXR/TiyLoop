async function sessionRequest(path: '/api/auth/password' | '/api/auth/logout', signal: AbortSignal, body?: string) {
  const response = await fetch(path, {
    method: 'POST',
    credentials: 'same-origin',
    cache: 'no-store',
    redirect: 'error',
    signal: AbortSignal.any([signal, AbortSignal.timeout(40_000)]),
    ...(body ? { body, headers: { 'Content-Type': 'application/json' } } : {}),
  })
  // The browser handles cookies. The UI uses status and a separate Catalog read.
  void response.body?.cancel().catch(() => {})
  return response.status
}

export function signIn(login: string, password: string, signal: AbortSignal) {
  return sessionRequest('/api/auth/password', signal, JSON.stringify({ login, password }))
}

export function signOut(signal: AbortSignal) {
  return sessionRequest('/api/auth/logout', signal)
}
