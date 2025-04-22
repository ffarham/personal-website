import './App.css'

import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import HomePage from './pages/home/HomePage';

function App() {

  return (
    <Router>
      {/* <div className="flex flex-col items-center min-h-screen"> */}
        {/* <Navbar /> */}
        {/* <main className="flex-grow"> */}
          <Routes>
            <Route exact path="/" element={<HomePage />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        {/* </main> */}
        {/* <Footer /> */}
      {/* </div> */}
    </Router>
  )
}

export default App
