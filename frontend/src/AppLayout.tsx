import { Link, Outlet } from 'react-router'

function AppLayout() {
  return (
    <div className="layout">
      <header className="header">
        <Link className="brand" to="/">
          Календарь звонков
        </Link>

        <nav className="nav" aria-label="Основная навигация">
          <Link className="nav__link" to="/book">
            Записаться
          </Link>
          <Link className="nav__link" to="/owner">
            Панель владельца
          </Link>
        </nav>
      </header>

      <main className="main">
        <Outlet />
      </main>
    </div>
  )
}

export default AppLayout
