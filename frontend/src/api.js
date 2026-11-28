const API_URL = (import.meta.env.VITE_API_URL || '').replace(/\/$/, '')

export async function api(path, options = {}) {
  const token = localStorage.getItem('taskflow_token')
  const response = await fetch(`${API_URL}${path}`, {
    ...options,
    headers: {
      ...(options.body ? { 'Content-Type': 'application/json' } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  })

  if (response.status === 401 && token) {
    localStorage.removeItem('taskflow_token')
    window.dispatchEvent(new Event('taskflow:unauthorized'))
  }

  const payload = response.status === 204 ? null : await response.json().catch(() => null)
  if (!response.ok) {
    throw new Error(payload?.error || 'Не удалось выполнить запрос')
  }
  return payload
}

export const authApi = {
  login: (email, password) => api('/users/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  register: (data) => api('/users/register', { method: 'POST', body: JSON.stringify(data) }),
  me: () => api('/users/me'),
}

export const taskApi = {
  list: () => api('/tasks'),
  create: (task) => api('/tasks', { method: 'POST', body: JSON.stringify(task) }),
  update: (id, task) => api(`/tasks/${id}`, { method: 'PUT', body: JSON.stringify(task) }),
  remove: (id) => api(`/tasks/${id}`, { method: 'DELETE' }),
}

export const userApi = {
  list: () => api('/users'),
  create: (user) => api('/admin/users', { method: 'POST', body: JSON.stringify(user) }),
  role: (id, role) => api(`/admin/users/${id}/role`, { method: 'PATCH', body: JSON.stringify({ role }) }),
  remove: (id) => api(`/admin/users/${id}`, { method: 'DELETE' }),
  stats: () => api('/admin/stats'),
}
