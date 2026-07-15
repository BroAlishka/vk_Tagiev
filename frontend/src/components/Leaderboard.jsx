export default function Leaderboard({ leaderboard = [], title = 'Таблица результатов', framed = true }) {
  return (
    <section className={framed ? 'card' : 'leaderboard'}>
      <h2>{title}</h2>
      {leaderboard.length === 0 ? (
        <p className="muted">Пока нет результатов.</p>
      ) : (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Место</th>
                <th>Участник</th>
                <th>Баллы</th>
              </tr>
            </thead>
            <tbody>
              {leaderboard.map((item, index) => (
                <tr key={item.user_id}>
                  <td>{index + 1}</td>
                  <td>{item.display_name}</td>
                  <td>{item.points}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
