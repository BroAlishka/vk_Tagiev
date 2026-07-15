import { Navigate, Route, Routes } from 'react-router-dom'
import { getUser, isLoggedIn } from './auth'
import Navbar from './components/Navbar'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import OrganizerDashboard from './pages/OrganizerDashboard'
import CreateQuizPage from './pages/CreateQuizPage'
import QuestionsPage from './pages/QuestionsPage'
import RoomControlPage from './pages/RoomControlPage'
import JoinRoomPage from './pages/JoinRoomPage'
import PlayerRoomPage from './pages/PlayerRoomPage'
import HistoryPage from './pages/HistoryPage'

function ProtectedPage({ role, children }) {
  if (!isLoggedIn()) {
    return <Navigate to="/login" replace />
  }
  if (role && getUser()?.role !== role) {
    return <Navigate to={getUser()?.role === 'organizer' ? '/organizer' : '/join'} replace />
  }
  return children
}

function HomeRedirect() {
  if (!isLoggedIn()) return <Navigate to="/login" replace />
  return <Navigate to={getUser()?.role === 'organizer' ? '/organizer' : '/join'} replace />
}

export default function App() {
  return (
    <>
      <Navbar />
      <main className="container">
        <Routes>
          <Route path="/" element={<HomeRedirect />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />

          <Route path="/organizer" element={
            <ProtectedPage role="organizer"><OrganizerDashboard /></ProtectedPage>
          } />
          <Route path="/organizer/quizzes/new" element={
            <ProtectedPage role="organizer"><CreateQuizPage /></ProtectedPage>
          } />
          <Route path="/organizer/quizzes/:quizId/questions" element={
            <ProtectedPage role="organizer"><QuestionsPage /></ProtectedPage>
          } />
          <Route path="/organizer/quizzes/:quizId/room" element={
            <ProtectedPage role="organizer"><RoomControlPage /></ProtectedPage>
          } />
          <Route path="/organizer/rooms/:roomId" element={
            <ProtectedPage role="organizer"><RoomControlPage /></ProtectedPage>
          } />

          <Route path="/join" element={
            <ProtectedPage role="participant"><JoinRoomPage /></ProtectedPage>
          } />
          <Route path="/player/rooms/:roomId" element={
            <ProtectedPage role="participant"><PlayerRoomPage /></ProtectedPage>
          } />
          <Route path="/history" element={
            <ProtectedPage><HistoryPage /></ProtectedPage>
          } />

          <Route path="*" element={<HomeRedirect />} />
        </Routes>
      </main>
    </>
  )
}
