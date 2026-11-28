import { useMemo, useState } from 'react'
import { CalendarDays, MoreHorizontal, Plus, Search, SlidersHorizontal } from 'lucide-react'

const columns = [
  { id: 'todo', label: 'К выполнению' },
  { id: 'in_progress', label: 'В работе' },
  { id: 'done', label: 'Готово' },
  { id: 'cancelled', label: 'Отменено' },
]

export default function TaskBoard({ tasks, users, user, onCreate, onEdit, onDelete, onStatus }) {
  const [query, setQuery] = useState('')
  const [priority, setPriority] = useState('all')
  const filtered = useMemo(() => tasks.filter((task) => {
    const matches = `${task.title} ${task.description}`.toLowerCase().includes(query.toLowerCase())
    return matches && (priority === 'all' || task.priority === priority)
  }), [tasks, query, priority])
  const canManage = user.role !== 'employee'

  return <>
    <section className="page-heading compact"><div><p className="eyebrow dark">Рабочий процесс</p><h1>Задачи</h1><p>{filtered.length} задач в текущем представлении</p></div>{canManage && <button className="primary-button" onClick={onCreate}><Plus size={18} />Новая задача</button>}</section>
    <div className="board-toolbar"><div className="search-field"><Search size={18} /><input placeholder="Найти задачу…" value={query} onChange={(e) => setQuery(e.target.value)} /></div><label className="filter-select"><SlidersHorizontal size={17} /><select value={priority} onChange={(e) => setPriority(e.target.value)}><option value="all">Все приоритеты</option><option value="critical">Критичный</option><option value="high">Высокий</option><option value="medium">Средний</option><option value="low">Низкий</option></select></label></div>
    <div className="kanban">{columns.map((column) => {
      const list = filtered.filter((task) => task.status === column.id)
      return <section className="kanban-column" key={column.id}><header><span className={`column-dot ${column.id}`} /><h2>{column.label}</h2><b>{list.length}</b></header><div className="kanban-list">{list.map((task) => <TaskCard key={task.id} task={task} users={users} user={user} canManage={canManage} onEdit={onEdit} onDelete={onDelete} onStatus={onStatus} />)}{list.length === 0 && <div className="empty-column">Здесь пока пусто</div>}</div></section>
    })}</div>
  </>
}

function TaskCard({ task, users, user, canManage, onEdit, onDelete, onStatus }) {
  const [menu, setMenu] = useState(false)
  const assignee = users.find((item) => item.id === task.assigned_to)
  return <article className="task-card"><div className="task-card-top"><span className={`priority-label ${task.priority}`}>{priorityLabel(task.priority)}</span><button onClick={() => setMenu(!menu)}><MoreHorizontal size={18} /></button>{menu && <div className="card-menu">{canManage && <button onClick={() => onEdit(task)}>Редактировать</button>}<label>Статус<select value={task.status} onChange={(e) => { onStatus(task, e.target.value); setMenu(false) }}><option value="todo">К выполнению</option><option value="in_progress">В работе</option><option value="done">Готово</option><option value="cancelled">Отменено</option></select></label>{canManage && <button className="danger" onClick={() => onDelete(task.id)}>Удалить</button>}</div>}</div><h3>{task.title}</h3><p>{task.description}</p><footer><span className="avatar tiny">{(assignee?.email || user.email).slice(0, 2).toUpperCase()}</span><span className="assignee-email">{assignee?.email || (task.assigned_to === user.id ? user.email : `#${task.assigned_to}`)}</span>{task.deadline && <time className={new Date(task.deadline) < new Date() && task.status !== 'done' ? 'overdue' : ''}><CalendarDays size={14} />{new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short' }).format(new Date(task.deadline))}</time>}</footer></article>
}

function priorityLabel(value) { return ({ low: 'Низкий', medium: 'Средний', high: 'Высокий', critical: 'Критичный' })[value] }
