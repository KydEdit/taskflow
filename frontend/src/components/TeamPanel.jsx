import { useState } from 'react'
import { Mail, Plus, ShieldCheck, Trash2, UserCog, Users, X } from 'lucide-react'
import { userApi } from '../api'

export default function TeamPanel({ users, currentUser, admin, stats, onChanged }) {
  const [createOpen, setCreateOpen] = useState(false)
  const [error, setError] = useState('')

  const changeRole = async (id, role) => {
    setError('')
    try { await userApi.role(id, role); await onChanged() } catch (err) { setError(translate(err.message)) }
  }
  const remove = async (id) => {
    if (!window.confirm('Удалить пользователя из компании?')) return
    setError('')
    try { await userApi.remove(id); await onChanged() } catch (err) { setError(translate(err.message)) }
  }

  return <>
    <section className="page-heading compact"><div><p className="eyebrow dark">{admin ? 'Управление доступом' : 'Люди и роли'}</p><h1>{admin ? 'Админка' : 'Команда'}</h1><p>{admin ? 'Пользователи, роли и безопасность компании.' : `${users.length} участников рабочего пространства.`}</p></div>{admin && <button className="primary-button" onClick={() => setCreateOpen(true)}><Plus size={18} />Добавить пользователя</button>}</section>
    {admin && stats && <section className="mini-metrics"><div><Users /><span>Пользователи<strong>{stats.users}</strong></span></div><div><ShieldCheck /><span>Администраторы<strong>{stats.admins}</strong></span></div><div><UserCog /><span>Менеджеры<strong>{stats.managers}</strong></span></div><div><Mail /><span>Сотрудники<strong>{stats.employees}</strong></span></div></section>}
    {error && <div className="page-error">{error}</div>}
    <section className="panel team-panel"><div className="panel-header"><div><h2>Участники компании</h2><p>Все аккаунты относятся только к компании #{currentUser.company_id}</p></div></div><div className="team-table"><div className="team-row head"><span>Пользователь</span><span>Роль</span><span>Добавлен</span><span /></div>{users.map((user) => <div className="team-row" key={user.id}><div className="team-person"><span className="avatar">{user.email.slice(0,2).toUpperCase()}</span><span><strong>{user.email}</strong><small>{user.id === currentUser.id ? 'Вы' : `ID ${user.id}`}</small></span></div><div>{admin ? <select className={`role-select ${user.role}`} value={user.role} onChange={(e) => changeRole(user.id, e.target.value)}><option value="employee">Сотрудник</option><option value="manager">Менеджер</option><option value="admin">Администратор</option></select> : <span className={`role-badge ${user.role}`}>{roleLabel(user.role)}</span>}</div><time>{user.created_at ? new Intl.DateTimeFormat('ru-RU').format(new Date(user.created_at)) : '—'}</time><div>{admin && user.id !== currentUser.id && <button className="icon-danger" onClick={() => remove(user.id)} aria-label="Удалить"><Trash2 size={17} /></button>}</div></div>)}</div></section>
    {createOpen && <CreateUserModal onClose={() => setCreateOpen(false)} onCreated={async () => { setCreateOpen(false); await onChanged() }} />}
  </>
}

function CreateUserModal({ onClose, onCreated }) {
  const [form, setForm] = useState({ email: '', password: '', role: 'employee' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const submit = async (event) => {
    event.preventDefault(); setBusy(true); setError('')
    try { await userApi.create(form); await onCreated() } catch (err) { setError(translate(err.message)); setBusy(false) }
  }
  return <div className="modal-backdrop" onMouseDown={(e) => e.target === e.currentTarget && onClose()}><section className="modal small"><header><div><p className="eyebrow dark">Новый аккаунт</p><h2>Добавить пользователя</h2></div><button onClick={onClose}><X size={21} /></button></header><form onSubmit={submit}><label className="full">Email<input type="email" required value={form.email} onChange={(e) => setForm({...form, email:e.target.value})} placeholder="name@company.ru" /></label><label className="full">Временный пароль<input type="password" required minLength="8" value={form.password} onChange={(e) => setForm({...form, password:e.target.value})} placeholder="Не менее 8 символов" /></label><label className="full">Роль<select value={form.role} onChange={(e) => setForm({...form, role:e.target.value})}><option value="employee">Сотрудник</option><option value="manager">Менеджер</option><option value="admin">Администратор</option></select></label>{error && <div className="form-error full">{error}</div>}<footer className="modal-actions full"><button type="button" className="secondary-button" onClick={onClose}>Отмена</button><button className="primary-button" disabled={busy}>{busy ? 'Создаём…' : 'Создать аккаунт'}</button></footer></form></section></div>
}

function roleLabel(role) { return ({ admin: 'Администратор', manager: 'Менеджер', employee: 'Сотрудник' })[role] || role }
function translate(value) { const map = { 'duplicate email': 'Пользователь с таким email уже существует', 'invalid role': 'Недопустимая роль', 'company must have at least one administrator': 'В компании должен остаться хотя бы один администратор', 'you cannot delete your own account': 'Нельзя удалить собственный аккаунт', "reassign or delete the user's tasks first": 'Сначала переназначьте или удалите задачи пользователя' }; return map[value] || value }
