import { useState } from 'react'
import { X } from 'lucide-react'

export default function TaskModal({ task, users, currentUser, onClose, onSave }) {
  const initialDeadline = task?.deadline ? new Date(task.deadline).toISOString().slice(0, 16) : ''
  const [form, setForm] = useState({
    title: task?.title || '',
    description: task?.description || '',
    assigned_to: task?.assigned_to || users[0]?.id || currentUser.id,
    status: task?.status || 'todo',
    priority: task?.priority || 'medium',
    deadline: initialDeadline,
  })
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      await onSave({ ...form, assigned_to: Number(form.assigned_to), deadline: form.deadline ? new Date(form.deadline).toISOString() : null })
    } catch (err) {
      setError(translate(err.message))
      setBusy(false)
    }
  }

  return <div className="modal-backdrop" onMouseDown={(e) => e.target === e.currentTarget && onClose()}><section className="modal"><header><div><p className="eyebrow dark">{task ? `Задача #${task.id}` : 'Новая задача'}</p><h2>{task ? 'Редактировать задачу' : 'Создать задачу'}</h2></div><button onClick={onClose}><X size={21} /></button></header><form onSubmit={submit}>
    <label className="full">Название<input required maxLength="255" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder="Что нужно сделать?" /></label>
    <label className="full">Описание<textarea required maxLength="1000" rows="4" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} placeholder="Добавьте контекст и критерии готовности" /></label>
    <label>Исполнитель<select value={form.assigned_to} onChange={(e) => setForm({ ...form, assigned_to: e.target.value })}>{users.length ? users.map((user) => <option key={user.id} value={user.id}>{user.email}</option>) : <option value={currentUser.id}>{currentUser.email}</option>}</select></label>
    <label>Срок<input type="datetime-local" value={form.deadline} onChange={(e) => setForm({ ...form, deadline: e.target.value })} /></label>
    <label>Статус<select value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value })}><option value="todo">К выполнению</option><option value="in_progress">В работе</option><option value="done">Готово</option><option value="cancelled">Отменено</option></select></label>
    <label>Приоритет<select value={form.priority} onChange={(e) => setForm({ ...form, priority: e.target.value })}><option value="low">Низкий</option><option value="medium">Средний</option><option value="high">Высокий</option><option value="critical">Критичный</option></select></label>
    {error && <div className="form-error full">{error}</div>}
    <footer className="modal-actions full"><button type="button" className="secondary-button" onClick={onClose}>Отмена</button><button className="primary-button" disabled={busy}>{busy ? 'Сохраняем…' : task ? 'Сохранить' : 'Создать задачу'}</button></footer>
  </form></section></div>
}

function translate(value) {
  const map = { 'invalid deadline': 'Срок должен быть в будущем', 'invalid assignee': 'Выбранный исполнитель недоступен', 'invalid title': 'Проверьте название задачи', 'invalid description': 'Добавьте описание задачи' }
  return map[value] || value
}
