export const API_BASE_URL =
    import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

export const WS_BASE_URL =
    import.meta.env.VITE_WS_URL ?? 'ws://localhost:8080'

// apiFetch : Send a typed JSON HTTP request to the Go backend with optional JWT token.
export async function apiFetch<T>(
    path: string,
    options: RequestInit = {},
    token?: string | null,
): Promise<T> {
    const headers: Record<string, string> = {
        'Content-Type': 'application/json',
        ...((options.headers as Record<string, string>) ?? {}),
    }
    if (token) {
        headers.Authorization = `Bearer ${token}`
    }

    const res = await fetch(`${API_BASE_URL}${path}`, {
        ...options,
        headers,
    })

    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
        throw new Error(data.error || `Request failed (${res.status})`)
    }
    return data as T
}