import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { apiFetch } from '../api'

export default function CreateQuizPage() {
  const navigate = useNavigate()
  const [categories, setCategories] = useState([])
  const [form, setForm] = useState({
    title: '',
    description: '',
    default_time_limit_seconds: 30,
    category_ids: [],
  })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    apiFetch('/categories').then(setCategories).catch((err) => setError(err.message))
  }, [])

  function toggleCategory(categoryId) {
    const selected = form.category_ids.includes(categoryId)
    setForm({
      ...form,
      category_ids: selected
        ? form.category_ids.filter((id) => id !== categoryId)
        : [...form.category_ids, categoryId],
    })
  }

  async function handleSubmit(event) {
    event.preventDefault()
    setLoading(true)
    setError('')
    try {
      const quiz = await apiFetch('/quizzes', {
        method: 'POST',
        body: JSON.stringify({
          ...form,
          description: form.description || null,
          default_time_limit_seconds: Number(form.default_time_limit_seconds),
        }),
      })
      navigate(`/organizer/quizzes/${quiz.id}/questions`)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <section>
      <Link to="/organizer">← Назад к квизам</Link>
      <div className="card form-card">
        <h1>Новый квиз</h1>
        <form onSubmit={handleSubmit}>
          <label>
            Название
            <input required value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })} />
          </label>
          <label>
            Описание
            <textarea rows="3" value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })} />
          </label>
          <label>
            Время на вопрос по умолчанию, секунд
            <input type="number" min="5" max="300" required
              value={form.default_time_limit_seconds}
              onChange={(e) => setForm({ ...form, default_time_limit_seconds: e.target.value })} />
          </label>
          <fieldset>
            <legend>Категории</legend>
            <div className="checkbox-list">
              {categories.map((category) => (
                <label className="checkbox-label" key={category.id}>
                  <input type="checkbox" checked={form.category_ids.includes(category.id)}
                    onChange={() => toggleCategory(category.id)} />
                  {category.name}
                </label>
              ))}
            </div>
          </fieldset>
          {error && <p className="error">{error}</p>}
          <button disabled={loading}>{loading ? 'Создаём...' : 'Создать квиз'}</button>
        </form>
      </div>
    </section>
  )
}
