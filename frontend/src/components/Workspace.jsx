import { useEffect, useMemo, useState } from 'react'
import { BarChart3, Bell, CalendarDays, CheckCircle2, ChevronDown, ClipboardList, LayoutDashboard, Layers3, LogOut, Menu, Plus, ShieldCheck, Users, X } from 'lucide-react'
import { taskApi, userApi } from '../api'
import TaskBoard from './TaskBoard'
import TaskModal from './TaskModal'
import TeamPanel from './TeamPanel'

const navigation = [
  { id: 'overview', label: 'Обзор', icon: LayoutDashboard },
  { id: 'tasks', label: 'Задачи', icon: ClipboardList },
  { id: 'team', label: 'Команда', icon: Users, restricted: true },
  { id: 'admin', label: 'Админка', icon: ShieldCheck, admin: true },
]

export default function Workspace({ user, onLogout }) {
  const [section, setSection] = useState('overview')
  const [tasks, setTasks] = useState([])
  const [users, setUsers] = useState([])
  const [stats, setStats] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [taskModal, setTaskModal] = useState(null)
  const [sidebarOpen, setSidebarOpen] = useState(false)

  const canManageTasks = user.role === 'admin' || user.role === 'manager'

  const reload = async () => {
    setError('')
    try {
      const calls = [taskApi.list()]
      if (user.role !== 'employee') calls.push(userApi.list())
      if (user.role === 'admin') calls.push(userApi.stats())
      const [taskList, userList = [], adminStats = null] = await Promise.all(calls)
      setTasks(taskList || [])
      setUsers(userList || [])
      setStats(adminStats)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { reload() }, [])

  const counts = useMemo(() => ({
    all: tasks.length,
    active: tasks.filter((task) => task.status === 'in_progress').length,
    done: tasks.filter((task) => task.status === 'done').length,
    urgent: tasks.filter((task) => task.priority === 'critical' && task.status !== 'done').length,
  }), [tasks])

  const saveTask = async (data) => {
    if (taskModal?.id) await taskApi.update(taskModal.id, data)
    else await taskApi.create(data)
    setTaskModal(null)
    await reload()
  }

  const removeTask = async (id) => {
    if (!window.confirm('Удалить задачу? Это действие нельзя отменить.')) return
    await taskApi.remove(id)
    await reload()
  }

  const updateStatus = async (task, status) => {
    await taskApi.update(task.id, { ...task, status })
    await reload()
  }

  const openSection = (id) => {
    setSection(id)
    setSidebarOpen(false)
  }

  return (
    <div className="workspace">
      <aside className={`sidebar ${sidebarOpen ? 'open' : ''}`}>
        <div className="sidebar-top">
          <div className="brand"><span className="brand-symbol"><Layers3 size={19} /></span>TaskFlow</div>
          <button className="mobile-close" onClick={() => setSidebarOpen(false)}><X size={20} /></button>
        </div>
        <nav>
          <p className="nav-label">Рабочее пространство</p>
          {navigation.filter((item) => (!item.restricted || user.role !== 'employee') && (!item.admin || user.role === 'admin')).map((item) => {
            const Icon = item.icon
            return <button key={item.id} className={section === item.id ? 'active' : ''} onClick={() => openSection(item.id)}><Icon size={18} /><span>{item.label}</span>{item.id === 'tasks' && <b>{tasks.length}</b>}</button>
          })}
        </nav>
        <div className="sidebar-bottom">
          <div className="sidebar-help"><BarChart3 size={20} /><strong>Рабочий ритм</strong><span>{counts.done} задач завершено</span><div><i style={{ width: `${tasks.length ? Math.round((counts.done / tasks.length) * 100) : 0}%` }} /></div></div>
          <button className="profile-card" onClick={onLogout} title="Выйти">
            <span className="avatar">{initials(user.email)}</span>
            <span><strong>{user.email.split('@')[0]}</strong><small>{roleLabel(user.role)}</small></span>
            <LogOut size={17} />
          </button>
        </div>
      </aside>
      {sidebarOpen && <button className="sidebar-scrim" onClick={() => setSidebarOpen(false)} />}

      <main className="main-content">
        <header className="topbar">
          <button className="menu-button" onClick={() => setSidebarOpen(true)}><Menu size={21} /></button>
          <div className="topbar-title"><span>Компания #{user.company_id}</span><ChevronDown size={15} /></div>
          <div className="topbar-actions"><button aria-label="Уведомления"><Bell size={19} /><i /></button><div className="avatar small">{initials(user.email)}</div></div>
        </header>

        <div className="content-wrap">
          {error && <div className="page-error">{error}<button onClick={reload}>Повторить</button></div>}
          {loading ? <PageSkeleton /> : (
            <>
              {section === 'overview' && <Overview user={user} tasks={tasks} users={users} counts={counts} stats={stats} onAllTasks={() => setSection('tasks')} onCreate={() => setTaskModal({})} canManage={canManageTasks} />}
              {section === 'tasks' && <TaskBoard tasks={tasks} users={users} user={user} onCreate={() => setTaskModal({})} onEdit={setTaskModal} onDelete={removeTask} onStatus={updateStatus} />}
              {section === 'team' && <TeamPanel users={users} currentUser={user} admin={false} onChanged={reload} />}
              {section === 'admin' && <TeamPanel users={users} currentUser={user} admin stats={stats} onChanged={reload} />}
            </>
          )}
        </div>
      </main>

      {taskModal && <TaskModal task={taskModal.id ? taskModal : null} users={users} currentUser={user} onClose={() => setTaskModal(null)} onSave={saveTask} />}
    </div>
  )
}

function Overview({ user, tasks, users, counts, stats, onAllTasks, onCreate, canManage }) {
  const nearest = [...tasks].filter((task) => task.deadline && task.status !== 'done').sort((a, b) => new Date(a.deadline) - new Date(b.deadline)).slice(0, 4)
  const cards = [
    { label: 'Всего задач', value: counts.all, note: 'в рабочем пространстве', tone: 'ink', icon: ClipboardList },
    { label: 'В работе', value: counts.active, note: 'требуют внимания', tone: 'blue', icon: BarChart3 },
    { label: 'Завершено', value: counts.done, note: `${counts.all ? Math.round(counts.done / counts.all * 100) : 0}% от общего числа`, tone: 'green', icon: CheckCircle2 },
    { label: 'Критичные', value: counts.urgent, note: 'незакрытых задач', tone: 'orange', icon: Bell },
  ]
  return <>
    <section className="page-heading"><div><p className="eyebrow dark">{formatDate(new Date())}</p><h1>Добрый день, {user.email.split('@')[0]}.</h1><p>Вот что происходит в вашей команде сегодня.</p></div>{canManage && <button className="primary-button" onClick={onCreate}><Plus size={18} />Новая задача</button>}</section>
    <section className="metric-grid">{cards.map(({ label, value, note, tone, icon: Icon }) => <article className={`metric-card ${tone}`} key={label}><div><span>{label}</span><strong>{value}</strong><small>{note}</small></div><i><Icon size={20} /></i></article>)}</section>
    <section className="overview-grid">
      <article className="panel task-preview"><div className="panel-header"><div><h2>Ближайшие сроки</h2><p>Задачи, которым скоро понадобится внимание</p></div><button className="text-button" onClick={onAllTasks}>Все задачи <span>→</span></button></div>
        {nearest.length ? <div className="deadline-list">{nearest.map((task) => <div key={task.id}><span className={`priority-dot ${task.priority}`} /><div><strong>{task.title}</strong><small>{assigneeName(task.assigned_to, users, user)}</small></div><time><CalendarDays size={15} />{shortDate(task.deadline)}</time><span className={`status-chip ${task.status}`}>{statusLabel(task.status)}</span></div>)}</div> : <EmptyMini text="Нет задач с ближайшим сроком" />}
      </article>
      <article className="panel rhythm-panel"><div className="panel-header"><div><h2>Ритм команды</h2><p>Распределение текущей работы</p></div></div><Donut tasks={tasks} /><div className="rhythm-legend"><span><i className="todo" />К выполнению <b>{tasks.filter((t) => t.status === 'todo').length}</b></span><span><i className="in_progress" />В работе <b>{counts.active}</b></span><span><i className="done" />Готово <b>{counts.done}</b></span></div></article>
    </section>
    {user.role === 'admin' && stats && <section className="admin-strip"><ShieldCheck size={22} /><div><strong>Административная сводка</strong><span>{stats.users} пользователей · {stats.admins} администраторов · {stats.managers} менеджеров</span></div><button onClick={() => window.scrollTo({ top: 0, behavior: 'smooth' })}>Система работает</button></section>}
  </>
}

function Donut({ tasks }) {
  const total = tasks.length || 1
  const done = tasks.filter((t) => t.status === 'done').length
  const active = tasks.filter((t) => t.status === 'in_progress').length
  const doneDeg = done / total * 360
  const activeDeg = active / total * 360
  return <div className="donut-wrap"><div className="donut" style={{ background: `conic-gradient(#66a987 0deg ${doneDeg}deg, #7894d8 ${doneDeg}deg ${doneDeg + activeDeg}deg, #e6e3da ${doneDeg + activeDeg}deg 360deg)` }}><div><strong>{tasks.length ? Math.round(done / tasks.length * 100) : 0}%</strong><span>готово</span></div></div></div>
}

function PageSkeleton() { return <div className="skeleton-page"><div /><div className="skeleton-cards">{[1,2,3,4].map((n) => <i key={n} />)}</div><div className="skeleton-panel" /></div> }
function EmptyMini({ text }) { return <div className="empty-mini"><CheckCircle2 size={24} /><span>{text}</span></div> }
function initials(email) { return email.slice(0, 2).toUpperCase() }
function roleLabel(role) { return ({ admin: 'Администратор', manager: 'Менеджер', employee: 'Сотрудник' })[role] || role }
function statusLabel(status) { return ({ todo: 'К выполнению', in_progress: 'В работе', done: 'Готово', cancelled: 'Отменено' })[status] }
function shortDate(value) { return new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short' }).format(new Date(value)) }
function formatDate(value) { return new Intl.DateTimeFormat('ru-RU', { weekday: 'long', day: 'numeric', month: 'long' }).format(value) }
function assigneeName(id, users, current) { const found = users.find((item) => item.id === id); return found?.email || (id === current.id ? current.email : `Сотрудник #${id}`) }
