import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { apiFetch, websocketURL } from '../api'
import Leaderboard from '../components/Leaderboard'

const statusLabels = {
  waiting: 'Ожидание участников',
  active: 'Квиз идёт',
  finished: 'Завершён',
  cancelled: 'Отменён',
}

export default function RoomControlPage() {
  const navigate = useNavigate()
  const { roomId, quizId } = useParams()
  const [room, setRoom] = useState(null)
  const [players, setPlayers] = useState([])
  const [currentQuestion, setCurrentQuestion] = useState(null)
  const [leaderboard, setLeaderboard] = useState([])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const activeRoomId = roomId || room?.id

  async function loadRoom(targetRoomId = activeRoomId) {
    if (!targetRoomId) return
    try {
      const roomData = await apiFetch(`/rooms/${targetRoomId}`)
      setRoom(roomData)
      const [playerData, leaderboardData] = await Promise.all([
        apiFetch(`/rooms/${targetRoomId}/players`),
        apiFetch(`/rooms/${targetRoomId}/leaderboard`),
      ])
      setPlayers(playerData)
      setLeaderboard(leaderboardData)

      if (roomData.status === 'active') {
        try {
          setCurrentQuestion(await apiFetch(`/rooms/${targetRoomId}/current-question`))
        } catch (err) {
          if (err.status !== 404) throw err
        }
      } else {
        setCurrentQuestion(null)
      }
    } catch (err) {
      setError(err.message)
    }
  }

  useEffect(() => {
    if (roomId) loadRoom(roomId)
  }, [roomId])

  useEffect(() => {
    if (!activeRoomId) return undefined

    const socket = new WebSocket(websocketURL(activeRoomId))

    socket.onopen = () => {
      loadRoom(activeRoomId)
    }
    socket.onmessage = (event) => {
      const message = JSON.parse(event.data)
      const payload = message.payload

      if (message.type === 'participant_joined') {
        setPlayers((items) => items.some((item) => item.user_id === payload.player.user_id)
          ? items
          : [...items, payload.player])
      }
      if (message.type === 'quiz_started' || message.type === 'question_started') {
        setRoom((value) => ({ ...value, status: 'active', current_question_id: payload.question.id }))
        setCurrentQuestion(payload)
      }
      if (message.type === 'question_finished') {
        setCurrentQuestion((value) => value?.question_session_id === payload.question_session_id ? null : value)
      }
      if (message.type === 'leaderboard_updated') {
        setLeaderboard(payload.leaderboard)
      }
      if (message.type === 'quiz_finished') {
        setRoom((value) => ({ ...value, status: 'finished', current_question_id: null }))
        setCurrentQuestion(null)
        setLeaderboard(payload.leaderboard)
      }
    }

    return () => socket.close()
  }, [activeRoomId])

  async function createRoom() {
    setBusy(true)
    setError('')
    try {
      const created = await apiFetch(`/quizzes/${quizId}/rooms`, { method: 'POST' })
      setRoom(created)
      navigate(`/organizer/rooms/${created.id}`, { replace: true })
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function roomAction(action) {
    setBusy(true)
    setError('')
    try {
      const data = await apiFetch(`/rooms/${activeRoomId}/${action}`, { method: 'POST' })
      setRoom((value) => ({ ...value, ...data.room }))
      await loadRoom(activeRoomId)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  if (!activeRoomId) {
    return (
      <section>
        <Link to="/organizer">← Назад к квизам</Link>
        <div className="card empty-state">
          <h1>Комната ещё не создана</h1>
          {error && <p className="error">{error}</p>}
          <button disabled={busy} onClick={createRoom}>Создать комнату</button>
        </div>
      </section>
    )
  }

  return (
    <section>
      <Link to="/organizer">← Назад к квизам</Link>
      <div className="page-heading room-heading">
        <h1>Управление комнатой</h1>
        <span className={`status status-${room?.status}`}>
          {room ? statusLabels[room.status] || 'Неизвестный статус' : 'Загрузка...'}
        </span>
      </div>
      {error && <p className="error">{error}</p>}

      <section className="card room-code-card">
        <p>Код для участников</p>
        <div className="room-code">{room?.code || '------'}</div>
        <div className="actions centered-actions">
          <button disabled={busy || room?.status !== 'waiting'} onClick={() => roomAction('start')}>Начать квиз</button>
          <button disabled={busy || room?.status !== 'active'} onClick={() => roomAction('next-question')}>Следующий вопрос</button>
          <button className="danger" disabled={busy || room?.status !== 'active'} onClick={() => roomAction('finish')}>Завершить квиз</button>
        </div>
      </section>

      <div className="two-columns room-columns">
        <section className="card">
          <h2>Участники ({players.length})</h2>
          {players.length === 0 ? <p className="muted">Ждём участников...</p> : (
            <ul className="plain-list">
              {players.map((player) => <li key={player.user_id}>{player.display_name}</li>)}
            </ul>
          )}
        </section>

        <section className="card">
          <h2>Текущий вопрос</h2>
          {!currentQuestion ? <p className="muted">Сейчас нет активного вопроса.</p> : (
            <div>
              <h3>{currentQuestion.question.text}</h3>
              {currentQuestion.question.image_url && (
                <img className="question-image" src={currentQuestion.question.image_url} alt="Иллюстрация вопроса" />
              )}
              <ol>
                {currentQuestion.question.options.map((option) => <li key={option.id}>{option.text}</li>)}
              </ol>
              <p className="muted">До: {new Date(currentQuestion.ends_at).toLocaleTimeString()}</p>
            </div>
          )}
        </section>
      </div>

      <Leaderboard leaderboard={leaderboard} />
    </section>
  )
}
