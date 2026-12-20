import { Link } from 'react-router'
import { useMeetingTypeCatalog } from './useMeetingTypeCatalog'

function BookPage() {
  const { catalog, reloadCatalog } = useMeetingTypeCatalog()

  return (
    <section className="card">
      <h1>Запись на встречу</h1>
      <p className="lead">Выберите подходящий тип встречи.</p>

      {catalog.status === 'loading' && (
        <p role="status">Загружаем типы встреч…</p>
      )}

      {catalog.status === 'error' && (
        <div className="catalog-state" role="alert">
          <p>Не удалось загрузить типы встреч.</p>
          <p>{catalog.message}</p>
          <button className="button" type="button" onClick={reloadCatalog}>
            Повторить
          </button>
        </div>
      )}

      {catalog.status === 'ready' && catalog.items.length === 0 && (
        <div className="catalog-state">
          <h2>Пока нет типов встреч</h2>
          <p>Владелец ещё не опубликовал варианты встреч.</p>
        </div>
      )}

      {catalog.status === 'ready' && catalog.items.length > 0 && (
        <ul className="meeting-list">
          {catalog.items.map((item) => (
            <li key={item.id}>
              <Link
                className="meeting-card meeting-card--link"
                to={`/book/${item.id}`}
              >
                <h2>{item.name}</h2>
                {item.description && <p>{item.description}</p>}
                <p className="meeting-duration">{item.durationMinutes} минут</p>
              </Link>
            </li>
          ))}
        </ul>
      )}

      <Link className="back-link" to="/">
        На главную
      </Link>
    </section>
  )
}

export default BookPage
