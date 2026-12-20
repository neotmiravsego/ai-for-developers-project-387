import { Link } from 'react-router'

const steps = [
  'Выберите тип встречи',
  'Выберите день и время',
  'Подтвердите запись',
]

function LandingPage() {
  return (
    <section className="card">
      <h1>Календарь звонков</h1>
      <p className="lead">
        Сервис бронирования встреч: владелец публикует типы встреч, гость
        выбирает свободный слот и подтверждает запись.
      </p>

      <ol className="steps">
        {steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </ol>

      <Link className="button" to="/book">
        Записаться
      </Link>
    </section>
  )
}

export default LandingPage
