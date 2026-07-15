import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { apiFetch } from '../api'

function emptyOption() {
  return { text: '', is_correct: false }
}

export default function QuestionsPage() {
  const { quizId } = useParams()
  const navigate = useNavigate()
  const [quiz, setQuiz] = useState(null)
  const [questions, setQuestions] = useState([])
  const [form, setForm] = useState({
    text: '', image_url: '', type: 'single', category_id: '',
    time_limit_seconds: '', points: 1, options: [emptyOption(), emptyOption()],
  })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [publishing, setPublishing] = useState(false)

  const nextPosition = useMemo(() => {
    return questions.reduce((max, item) => Math.max(max, item.position), 0) + 1
  }, [questions])

  async function loadPage() {
    setLoading(true)
    setError('')
    try {
      const [quizData, questionData] = await Promise.all([
        apiFetch(`/quizzes/${quizId}`),
        apiFetch(`/quizzes/${quizId}/questions`),
      ])
      setQuiz(quizData)
      setQuestions(questionData)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadPage()
  }, [quizId])

  function updateOption(index, patch) {
    setForm((current) => ({
      ...current,
      options: current.options.map((option, optionIndex) => {
        if (current.type === 'single' && patch.is_correct === true) {
          return { ...option, is_correct: optionIndex === index }
        }
        return optionIndex === index ? { ...option, ...patch } : option
      }),
    }))
  }

  function changeType(type) {
    setForm({
      ...form,
      type,
      options: form.options.map((option, index) => ({
        ...option,
        is_correct: type === 'single' ? index === form.options.findIndex((item) => item.is_correct) : option.is_correct,
      })),
    })
  }

  function removeOption(index) {
    if (form.options.length <= 2) return
    setForm({ ...form, options: form.options.filter((_, optionIndex) => optionIndex !== index) })
  }

  async function handleSubmit(event) {
    event.preventDefault()
    setSaving(true)
    setError('')
    try {
      await apiFetch(`/quizzes/${quizId}/questions`, {
        method: 'POST',
        body: JSON.stringify({
          text: form.text,
          image_url: form.image_url || null,
          type: form.type,
          category_id: form.category_id || null,
          time_limit_seconds: form.time_limit_seconds === '' ? null : Number(form.time_limit_seconds),
          points: Number(form.points),
          position: nextPosition,
          options: form.options.map((option, index) => ({
            text: option.text,
            is_correct: option.is_correct,
            position: index + 1,
          })),
        }),
      })
      setForm({
        text: '', image_url: '', type: 'single', category_id: '',
        time_limit_seconds: '', points: 1, options: [emptyOption(), emptyOption()],
      })
      await loadPage()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  async function deleteQuestion(questionId) {
    if (!window.confirm('Удалить этот вопрос?')) return
    try {
      await apiFetch(`/questions/${questionId}`, { method: 'DELETE' })
      await loadPage()
    } catch (err) {
      setError(err.message)
    }
  }

  async function finishQuiz() {
    if (questions.length === 0) {
      setError('Добавьте хотя бы один вопрос перед публикацией')
      return
    }

    setPublishing(true)
    setError('')
    try {
      await apiFetch(`/quizzes/${quizId}`, {
        method: 'PATCH',
        body: JSON.stringify({ status: 'published' }),
      })
      navigate('/organizer')
    } catch (err) {
      setError(err.message)
    } finally {
      setPublishing(false)
    }
  }

  return (
    <section>
      <Link to="/organizer">← Назад к квизам</Link>
      <div className="page-heading">
        <div>
          <h1>Вопросы: {quiz?.title || '...'}</h1>
          <p className="muted">Позиции вопросов и вариантов считаются автоматически.</p>
        </div>
        {quiz?.status === 'published' ? (
          <Link className="button" to="/organizer">Готово — к моим квизам</Link>
        ) : (
          <button disabled={publishing || questions.length === 0} onClick={finishQuiz}>
            {publishing ? 'Публикуем...' : 'Завершить и опубликовать'}
          </button>
        )}
      </div>
      {questions.length === 0 && quiz?.status !== 'published' && (
        <p className="muted">Чтобы опубликовать квиз, сначала добавьте хотя бы один вопрос.</p>
      )}
      {error && <p className="error">{error}</p>}

      <div className="two-columns">
        <section>
          <h2>Добавленные вопросы</h2>
          {loading ? <p>Загрузка...</p> : questions.length === 0 ? (
            <div className="card"><p>Вопросов пока нет.</p></div>
          ) : questions.map((question) => (
            <article className="card question-card" key={question.id}>
              <div className="card-row">
                <h3>{question.position}. {question.text}</h3>
                <button className="danger small" onClick={() => deleteQuestion(question.id)}>Удалить</button>
              </div>
              <p className="muted">{question.type}, {question.points} балл(а)</p>
              <ol>
                {question.options.map((option) => (
                  <li key={option.id} className={option.is_correct ? 'correct-option' : ''}>
                    {option.text} {option.is_correct ? '✓' : ''}
                  </li>
                ))}
              </ol>
            </article>
          ))}
        </section>

        <section className="card form-card">
          <h2>Добавить вопрос #{nextPosition}</h2>
          <form onSubmit={handleSubmit}>
            <label>
              Текст вопроса
              <textarea rows="3" required value={form.text}
                onChange={(e) => setForm({ ...form, text: e.target.value })} />
            </label>
            <label>
              Ссылка на картинку (необязательно)
              <input type="url" value={form.image_url}
                onChange={(e) => setForm({ ...form, image_url: e.target.value })} />
            </label>
            <div className="form-row">
              <label>
                Тип
                <select value={form.type} onChange={(e) => changeType(e.target.value)}>
                  <option value="single">Один ответ</option>
                  <option value="multiple">Несколько ответов</option>
                </select>
              </label>
              <label>
                Баллы
                <input type="number" min="1" required value={form.points}
                  onChange={(e) => setForm({ ...form, points: e.target.value })} />
              </label>
            </div>
            <div className="form-row">
              <label>
                Категория
                <select value={form.category_id}
                  onChange={(e) => setForm({ ...form, category_id: e.target.value })}>
                  <option value="">Без категории</option>
                  {quiz?.categories.map((category) => (
                    <option key={category.id} value={category.id}>{category.name}</option>
                  ))}
                </select>
              </label>
              <label>
                Время, секунд
                <input type="number" min="5" max="300" placeholder="По умолчанию"
                  value={form.time_limit_seconds}
                  onChange={(e) => setForm({ ...form, time_limit_seconds: e.target.value })} />
              </label>
            </div>

            <fieldset>
              <legend>Варианты ответа</legend>
              {form.options.map((option, index) => (
                <div className="option-row" key={index}>
                  <input required placeholder={`Вариант ${index + 1}`} value={option.text}
                    onChange={(e) => updateOption(index, { text: e.target.value })} />
                  <label className="checkbox-label correct-checkbox">
                    <input type="checkbox" checked={option.is_correct}
                      onChange={(e) => updateOption(index, { is_correct: e.target.checked })} />
                    верный
                  </label>
                  {form.options.length > 2 && (
                    <button type="button" className="danger small" onClick={() => removeOption(index)}>×</button>
                  )}
                </div>
              ))}
              {form.options.length < 8 && (
                <button type="button" className="secondary" onClick={() => setForm({
                  ...form, options: [...form.options, emptyOption()],
                })}>Добавить вариант</button>
              )}
            </fieldset>
            <button disabled={saving}>{saving ? 'Сохраняем...' : 'Добавить вопрос'}</button>
          </form>
        </section>
      </div>
    </section>
  )
}
