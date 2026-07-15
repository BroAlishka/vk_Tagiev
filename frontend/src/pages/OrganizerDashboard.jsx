import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { apiFetch } from '../api'

const statusLabels = {
  draft: 'Черновик',
  published: 'Опубликован',
  archived: 'В архиве',
}

export default function OrganizerDashboard() {
  const navigate = useNavigate()
  const [quizzes, setQuizzes] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [busyId, setBusyId] = useState('')

  async function loadQuizzes() {
    setLoading(true)
    setError('')
    try {
      setQuizzes(await apiFetch('/quizzes/my'))
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadQuizzes()
  }, [])

  async function publishQuiz(quizId) {
    setBusyId(quizId)
    setError('')
    try {
      await apiFetch(`/quizzes/${quizId}`, {
        method: 'PATCH',
        body: JSON.stringify({ status: 'published' }),
      })
      await loadQuizzes()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  async function createRoom(quizId) {
    setBusyId(quizId)
    setError('')
    try {
      const room = await apiFetch(`/quizzes/${quizId}/rooms`, { method: 'POST' })
      navigate(`/organizer/rooms/${room.id}`)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <h1>Мои квизы</h1>
          <p className="muted">Создайте вопросы, опубликуйте квиз и запустите комнату.</p>
        </div>
        <Link className="button" to="/organizer/quizzes/new">Создать квиз</Link>
      </div>

      {error && <p className="error">{error}</p>}
      {loading ? <p>Загрузка...</p> : quizzes.length === 0 ? (
        <div className="card"><p>У вас пока нет квизов.</p></div>
      ) : (
        <div className="card-list">
          {quizzes.map((quiz) => (
            <article className="card quiz-card" key={quiz.id}>
              <div className="card-row">
                <div>
                  <h2>{quiz.title}</h2>
                  <p>{quiz.description || 'Без описания'}</p>
                  <p className="muted">
                    Категории: {quiz.categories.length
                      ? quiz.categories.map((category) => category.name).join(', ')
                      : 'не выбраны'}
                  </p>
                </div>
                <span className={`status status-${quiz.status}`}>
                  {statusLabels[quiz.status] || 'Неизвестный статус'}
                </span>
              </div>
              <div className="actions">
                <Link className="button secondary" to={`/organizer/quizzes/${quiz.id}/questions`}>
                  Вопросы
                </Link>
                {quiz.status === 'draft' && (
                  <button className="secondary" disabled={busyId === quiz.id}
                    onClick={() => publishQuiz(quiz.id)}>
                    Опубликовать
                  </button>
                )}
                <button disabled={quiz.status !== 'published' || busyId === quiz.id}
                  onClick={() => createRoom(quiz.id)}>
                  Создать комнату
                </button>
              </div>
              {quiz.status !== 'published' && (
                <small className="muted">Комнату можно создать после публикации квиза.</small>
              )}
            </article>
          ))}
        </div>
      )}
    </section>
  )
}
