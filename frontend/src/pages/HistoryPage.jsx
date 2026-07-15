import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { apiFetch } from '../api'
import { getUser } from '../auth'
import Leaderboard from '../components/Leaderboard'

const statusLabels = {
  waiting: 'Ожидание участников',
  active: 'Квиз идёт',
  finished: 'Завершён',
  cancelled: 'Отменён',
}

function formatDate(value) {
  return value ? new Date(value).toLocaleString('ru-RU') : '—'
}

export default function HistoryPage() {
  const role = getUser()?.role
  const [rooms, setRooms] = useState([])
  const [leaderboards, setLeaderboards] = useState({})
  const [openRoomId, setOpenRoomId] = useState('')
  const [loadingRoomId, setLoadingRoomId] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    apiFetch('/rooms/history')
      .then(setRooms)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  async function toggleResults(roomId) {
    if (openRoomId === roomId) {
      setOpenRoomId('')
      return
    }
    setOpenRoomId(roomId)
    if (leaderboards[roomId]) return

    setLoadingRoomId(roomId)
    setError('')
    try {
      const items = await apiFetch(`/rooms/${roomId}/leaderboard`)
      setLeaderboards((current) => ({ ...current, [roomId]: items }))
    } catch (err) {
      setError(err.message)
      setOpenRoomId('')
    } finally {
      setLoadingRoomId('')
    }
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <h1>История игр</h1>
          <p className="muted">
            {role === 'organizer' ? 'Проведённые вами квизы.' : 'Квизы, в которых вы участвовали.'}
          </p>
        </div>
      </div>

      {error && <p className="error">{error}</p>}
      {loading ? <p>Загрузка...</p> : rooms.length === 0 ? (
        <div className="card empty-state">
          <h2>История пока пуста</h2>
          <p className="muted">Здесь появятся ваши игровые комнаты.</p>
        </div>
      ) : (
        <div className="card-list">
          {rooms.map((room) => {
            const canOpenRoom = room.status === 'waiting' || room.status === 'active'
            const roomPath = role === 'organizer'
              ? `/organizer/rooms/${room.id}`
              : `/player/rooms/${room.id}`

            return (
              <article className="card history-card" key={room.id}>
                <div className="card-row">
                  <div>
                    <h2>{room.quiz_title}</h2>
                    <p className="muted">Комната {room.code}</p>
                  </div>
                  <span className={`status status-${room.status}`}>
                    {statusLabels[room.status] || 'Неизвестный статус'}
                  </span>
                </div>

                <div className="history-facts">
                  <span>Создана: <strong>{formatDate(room.created_at)}</strong></span>
                  <span>Участников: <strong>{room.players_count}</strong></span>
                  {role === 'participant' && (
                    <span>Ваш результат: <strong>{room.my_points ?? 0}</strong></span>
                  )}
                </div>

                <div className="actions">
                  {canOpenRoom && <Link className="button" to={roomPath}>Открыть комнату</Link>}
                  {room.status === 'finished' && (
                    <button className="secondary" disabled={loadingRoomId === room.id}
                      onClick={() => toggleResults(room.id)}>
                      {loadingRoomId === room.id
                        ? 'Загрузка...'
                        : openRoomId === room.id ? 'Скрыть результаты' : 'Показать результаты'}
                    </button>
                  )}
                </div>

                {openRoomId === room.id && (
                  <div className="history-results">
                    <Leaderboard leaderboard={leaderboards[room.id] || []} framed={false} />
                  </div>
                )}
              </article>
            )
          })}
        </div>
      )}
    </section>
  )
}
