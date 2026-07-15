import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { apiFetch } from '../api'

export default function RegisterPage() {
  const navigate = useNavigate()
  const [form, setForm] = useState({ name: '', email: '', password: '', role: 'participant' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    setError('')
    setLoading(true)
    try {
      await apiFetch('/auth/register', {
        method: 'POST',
        body: JSON.stringify(form),
      })
      navigate('/login', { replace: true })
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="auth-card card">
      <h1>Регистрация</h1>
      <form onSubmit={handleSubmit}>
        <label>
          Имя
          <input required value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })} />
        </label>
        <label>
          Email
          <input type="email" required value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })} />
        </label>
        <label>
          Пароль (минимум 6 символов)
          <input type="password" minLength="6" required value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })} />
        </label>
        <label>
          Роль
          <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>
            <option value="participant">Участник</option>
            <option value="organizer">Организатор</option>
          </select>
        </label>
        {error && <p className="error">{error}</p>}
        <button disabled={loading}>{loading ? 'Создаём...' : 'Зарегистрироваться'}</button>
      </form>
      <p>Уже есть аккаунт? <Link to="/login">Войти</Link></p>
    </section>
  )
}
