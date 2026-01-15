import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import MainLayout from './components/Layout/MainLayout'
import Dashboard from './pages/Dashboard'
import Metrics from './pages/Metrics'
import Logs from './pages/Logs'
import Topology from './pages/Topology'
import Alerts from './pages/Alerts'
import Troubleshoot from './pages/Troubleshoot'
import Chat from './pages/Chat'
import Login from './pages/Login'

function App() {
  const isAuthenticated = !!localStorage.getItem('token')

  return (
    <Router>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route
          path="/*"
          element={
            isAuthenticated ? (
              <MainLayout>
                <Routes>
                  <Route path="/" element={<Dashboard />} />
                  <Route path="/metrics" element={<Metrics />} />
                  <Route path="/logs" element={<Logs />} />
                  <Route path="/topology" element={<Topology />} />
                  <Route path="/alerts" element={<Alerts />} />
                  <Route path="/troubleshoot" element={<Troubleshoot />} />
                  <Route path="/chat" element={<Chat />} />
                </Routes>
              </MainLayout>
            ) : (
              <Navigate to="/login" replace />
            )
          }
        />
      </Routes>
    </Router>
  )
}

export default App