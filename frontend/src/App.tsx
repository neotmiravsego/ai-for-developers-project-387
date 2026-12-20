import { Route, Routes } from 'react-router'
import './App.css'
import AppLayout from './AppLayout.tsx'
import LandingPage from './pages/LandingPage.tsx'
import BookPage from './pages/BookPage.tsx'
import AvailabilityPage from './pages/AvailabilityPage.tsx'
import OwnerPage from './pages/OwnerPage.tsx'
import NotFoundPage from './pages/NotFoundPage.tsx'

function App() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route index element={<LandingPage />} />
        <Route path="book" element={<BookPage />} />
        <Route path="book/:typeId" element={<AvailabilityPage />} />
        <Route path="owner" element={<OwnerPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  )
}

export default App
