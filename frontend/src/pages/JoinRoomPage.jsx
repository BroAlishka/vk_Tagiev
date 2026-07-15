import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { apiFetch } from '../api'
import { getUser } from '../auth'

export default function JoinRoomPage() {
  const navigate = useNavigate()
  const [form, setForm] = useState({ code: '', display_name: getUser()?.name || '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    setLoading(true)
    setError('')
    try {
      const data = await apiFetch('/rooms/join', {
        method: 'POST',
        body: JSON.stringify({ ...form, code: form.code.trim().toUpperCase() }),
      })
      navigate(`/player/rooms/${data.room.id}`)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="auth-card card">
      <h1>Войти в комнату</h1>
      <form onSubmit={handleSubmit}>
        <label>
          Код комнаты
          <input className="code-input" maxLength="6" required value={form.code}
            onChange={(e) => setForm({ ...form, code: e.target.value.toUpperCase() })} />
        </label>
        <label>
          Имя в игре
          <input maxLength="40" required value={form.display_name}
            onChange={(e) => setForm({ ...form, display_name: e.target.value })} />
        </label>
        {error && <p className="error">{error}</p>}
        <button disabled={loading}>{loading ? 'Подключаемся...' : 'Войти'}</button>
      </form>
    </section>
  )
}
