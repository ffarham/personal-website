import './App.css'

import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import HomePage from './pages/HomePage';
import TimelinePage from './pages/TimelinePage';
import ArticlesPage from './pages/ArticlesPage';

function App() {

  return (
    <div className="m-8 md:m-16 mb-16 md:mb-32">
      <Router>
        <Routes>
          <Route exact path="/" element={<HomePage />} />
          <Route exact path='/timeline' element={<TimelinePage />} />
          <Route exact path='/articles' element={<ArticlesPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Router>
    </div>
  )
}

export default App
