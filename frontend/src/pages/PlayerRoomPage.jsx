import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { apiFetch, websocketURL } from '../api'
import Leaderboard from '../components/Leaderboard'

export default function PlayerRoomPage() {
  const { roomId } = useParams()
  const [room, setRoom] = useState(null)
  const [currentQuestion, setCurrentQuestion] = useState(null)
  const [selected, setSelected] = useState([])
  const [leaderboard, setLeaderboard] = useState([])
  const [submitted, setSubmitted] = useState(false)
  const [finished, setFinished] = useState(false)
  const [error, setError] = useState('')
  const [sending, setSending] = useState(false)

  async function loadState() {
    try {
      const roomData = await apiFetch(`/rooms/${roomId}`)
      setRoom(roomData)
      setFinished(roomData.status === 'finished')
      setLeaderboard(await apiFetch(`/rooms/${roomId}/leaderboard`))
      if (roomData.status === 'active') {
        try {
          setCurrentQuestion(await apiFetch(`/rooms/${roomId}/current-question`))
        } catch (err) {
          if (err.status !== 404) throw err
        }
      }
    } catch (err) {
      setError(err.message)
    }
  }

  useEffect(() => {
    loadState()
  }, [roomId])

  useEffect(() => {
    const socket = new WebSocket(websocketURL(roomId))

    socket.onopen = () => {
      loadState()
    }
    socket.onmessage = (event) => {
      const message = JSON.parse(event.data)
      const payload = message.payload

      if (message.type === 'quiz_started' || message.type === 'question_started') {
        setCurrentQuestion(payload)
        setSelected([])
        setSubmitted(false)
        setFinished(false)
      }
      if (message.type === 'question_finished') {
        setCurrentQuestion((value) => value?.question_session_id === payload.question_session_id ? null : value)
      }
      if (message.type === 'leaderboard_updated') {
        setLeaderboard(payload.leaderboard)
      }
      if (message.type === 'quiz_finished') {
        setCurrentQuestion(null)
        setLeaderboard(payload.leaderboard)
        setFinished(true)
      }
    }

    return () => socket.close()
  }, [roomId])

  function selectOption(optionId) {
    if (!currentQuestion || submitted) return
    if (currentQuestion.question.type === 'single') {
      setSelected([optionId])
      return
    }
    setSelected((items) => items.includes(optionId)
      ? items.filter((id) => id !== optionId)
      : [...items, optionId])
  }

  async function submitAnswer(event) {
    event.preventDefault()
    if (selected.length === 0) {
      setError('Выберите хотя бы один вариант')
      return
    }
    setSending(true)
    setError('')
    try {
      await apiFetch(`/rooms/${roomId}/answers`, {
        method: 'POST',
        body: JSON.stringify({
          question_session_id: currentQuestion.question_session_id,
          selected_option_ids: selected,
        }),
      })
      setSubmitted(true)
    } catch (err) {
      setError(err.message)
    } finally {
      setSending(false)
    }
  }

  return (
    <section>
      <div className="page-heading">
        <h1>Комната {room?.code || ''}</h1>
      </div>
      {error && <p className="error">{error}</p>}

      {finished ? (
        <div className="card message-card">
          <h2>Квиз завершён</h2>
          <p>Итоговые результаты находятся ниже.</p>
        </div>
      ) : !currentQuestion ? (
        <div className="card waiting-card">
          <h2>Ждём вопрос...</h2>
          <p className="muted">Организатор скоро начнёт игру или переключит вопрос.</p>
        </div>
      ) : (
        <section className="card player-question">
          <p className="muted">Вопрос {currentQuestion.question.position}</p>
          <h2>{currentQuestion.question.text}</h2>
          {currentQuestion.question.image_url && (
            <img className="question-image" src={currentQuestion.question.image_url} alt="Иллюстрация вопроса" />
          )}
          <form onSubmit={submitAnswer}>
            <div className="answer-list">
              {currentQuestion.question.options.map((option) => (
                <label className={`answer-option ${selected.includes(option.id) ? 'selected' : ''}`} key={option.id}>
                  <input
                    type={currentQuestion.question.type === 'single' ? 'radio' : 'checkbox'}
                    name="answer"
                    checked={selected.includes(option.id)}
                    disabled={submitted}
                    onChange={() => selectOption(option.id)}
                  />
                  {option.text}
                </label>
              ))}
            </div>
            {submitted ? (
              <p className="success">Ответ отправлен</p>
            ) : (
              <button disabled={sending}>{sending ? 'Отправляем...' : 'Ответить'}</button>
            )}
          </form>
        </section>
      )}

      <Leaderboard leaderboard={leaderboard} title={finished ? 'Итоговые результаты' : 'Текущие результаты'} />
    </section>
  )
}
