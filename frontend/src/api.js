import { getToken } from './auth'

export const API_URL = (import.meta.env.VITE_API_URL || 'http://localhost:8080').replace(/\/$/, '')

export async function apiFetch(path, options = {}) {
  const headers = new Headers(options.headers || {})
  const token = getToken()

  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  let response
  try {
    response = await fetch(`${API_URL}${path}`, { ...options, headers })
  } catch {
    throw new Error('Не удалось подключиться к серверу')
  }

  const contentType = response.headers.get('content-type') || ''
  const data = response.status === 204
    ? null
    : contentType.includes('application/json')
      ? await response.json()
      : await response.text()

  if (!response.ok) {
    const error = new Error(data?.error || data || `Ошибка ${response.status}`)
    error.status = response.status
    throw error
  }

  return data
}

export function websocketURL(roomId) {
  const wsBase = API_URL.replace(/^http/, 'ws')
  return `${wsBase}/ws/rooms/${roomId}?token=${encodeURIComponent(getToken() || '')}`
}
