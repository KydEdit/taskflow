import { useState } from 'react'
import { ArrowRight, Check, Eye, EyeOff, Layers3 } from 'lucide-react'
import { authApi } from '../api'

export default function AuthScreen({ onAuthenticated }) {
  const [mode, setMode] = useState('login')
  const [showPassword, setShowPassword] = useState(false)
  const [form, setForm] = useState({ email: '', password: '', company_id: 1 })
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      if (mode === 'register') {
        await authApi.register({ ...form, company_id: Number(form.company_id) })
      }
      const { token } = await authApi.login(form.email, form.password)
      localStorage.setItem('taskflow_token', token)
      onAuthenticated(await authApi.me())
    } catch (err) {
      setError(translateError(err.message))
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="auth-shell">
      <section className="auth-story">
        <div className="brand brand-light"><span className="brand-symbol"><Layers3 size={19} /></span>TaskFlow</div>
        <div className="story-copy">
          <p className="eyebrow">Командное пространство</p>
          <h1>Работа видна.<br />Команда <em>в ритме.</em></h1>
          <p className="story-lead">Одна точка контроля для задач, сроков и ответственности. Без лишних статусов и бесконечных таблиц.</p>
          <div className="story-proof">
            <div><strong>01</strong><span>Прозрачные роли<br />и права доступа</span></div>
            <div><strong>02</strong><span>Задачи команды<br />в одном потоке</span></div>
            <div><strong>03</strong><span>Своя админка<br />без внешних панелей</span></div>
          </div>
        </div>
        <div className="orbit orbit-one" /><div className="orbit orbit-two" />
      </section>

      <section className="auth-panel">
        <div className="auth-card">
          <div className="auth-heading">
            <span className="mobile-brand"><Layers3 size={18} /> TaskFlow</span>
            <p className="eyebrow dark">{mode === 'login' ? 'С возвращением' : 'Новый участник'}</p>
            <h2>{mode === 'login' ? 'Войти в аккаунт' : 'Создать аккаунт'}</h2>
            <p>{mode === 'login' ? 'Продолжите с того места, где остановились.' : 'Регистрация создаёт аккаунт сотрудника.'}</p>
          </div>

          <form onSubmit={submit} className="auth-form">
            <label>Email<input type="email" autoComplete="email" required placeholder="name@company.ru" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></label>
            <label>Пароль<div className="password-field"><input type={showPassword ? 'text' : 'password'} autoComplete={mode === 'login' ? 'current-password' : 'new-password'} required minLength={8} placeholder="Не менее 8 символов" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} /><button type="button" aria-label="Показать пароль" onClick={() => setShowPassword(!showPassword)}>{showPassword ? <EyeOff size={18} /> : <Eye size={18} />}</button></div></label>
            {mode === 'register' && <label>ID компании<input type="number" min="1" required value={form.company_id} onChange={(e) => setForm({ ...form, company_id: e.target.value })} /><small>Уточните ID у администратора вашей команды.</small></label>}
            {error && <div className="form-error">{error}</div>}
            <button className="primary-button auth-submit" disabled={busy}>{busy ? 'Подождите…' : mode === 'login' ? 'Войти' : 'Зарегистрироваться'}<ArrowRight size={18} /></button>
          </form>

          <div className="auth-switch">{mode === 'login' ? 'Нет аккаунта?' : 'Уже есть аккаунт?'} <button onClick={() => { setMode(mode === 'login' ? 'register' : 'login'); setError('') }}>{mode === 'login' ? 'Зарегистрироваться' : 'Войти'}</button></div>
          <div className="secure-note"><Check size={14} /> Данные защищены, пароль хранится в виде bcrypt-хеша</div>
        </div>
      </section>
    </main>
  )
}

function translateError(message) {
  const messages = {
    'invalid email or password': 'Неверный email или пароль',
    'duplicate email': 'Пользователь с таким email уже существует',
    'company not found': 'Компания с таким ID не найдена',
    'invalid password': 'Пароль должен содержать от 8 до 72 символов',
  }
  return messages[message] || message
}
