import { Link } from 'react-router'

function NotFoundPage() {
  return (
    <section className="card">
      <h1>Страница не найдена</h1>
      <p className="lead">Такого адреса в сервисе нет.</p>

      <Link className="back-link" to="/">
        На главную
      </Link>
    </section>
  )
}

export default NotFoundPage
