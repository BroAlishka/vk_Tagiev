import { Link, useNavigate } from 'react-router-dom'
import { getUser, isLoggedIn, logout } from '../auth'

export default function Navbar() {
  const navigate = useNavigate()
  const user = getUser()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <header className="navbar">
      <div className="navbar-inner">
        <Link className="brand" to="/">QUIZLY</Link>
        <nav>
          {isLoggedIn() ? (
            <>
              <Link to={user?.role === 'organizer' ? '/organizer' : '/join'}>
                {user?.role === 'organizer' ? 'Мои квизы' : 'Войти в комнату'}
              </Link>
              <Link to="/history">История</Link>
              <span className="user-name">{user?.name}</span>
              <button className="link-button" onClick={handleLogout}>Выйти</button>
            </>
          ) : (
            <>
              <Link to="/login">Войти</Link>
              <Link to="/register">Регистрация</Link>
            </>
          )}
        </nav>
      </div>
    </header>
  )
}
