T
/api/v1/events/{id}
GET /api/v1/events/42


Успешный ответ — 200 OK:
{
  "id": 42,
  "event_id": "fbc6b03d-13ad-4e92-b8a5-a0a8dbde1641",
  "device_id": "sensor-001",
  "event_type": "temperature_exceeded",
  "occurred_at": "2026-11-16T10:00:00Z",
  "payload": {
    "temperature": 95.5,
    "threshold": 90
  },
  "created_at": "2026-11-16T10:00:01Z"
}

&res.ID,
		&res.EventID,
		&res.DeviceID,
		&res.EventType,
		&res.OccurredAt,
		&res.Payload,
	)
Endpoint получения списка событий
GET
/api/v1/events

Поддерживаем следующие query-параметры:
Параметр	Назначение
device_id	Фильтр по устройству
event_type	Фильтр по типу события
from	Начало периода
to	Конец периода
limit	Количество записей
offset	Смещение

Пример запроса:
GET /api/v1/events?device_id=sensor-001&limit=10&offset=0


Пример ответа:
{
  "items": [
    {
      "id": 42,
      "event_id": "fbc6b03d-13ad-4e92-b8a5-a0a8dbde1641",
      "device_id": "sensor-001",
      "event_type": "temperature_exceeded",
      "occurred_at": "2026-11-16T10:00:00Z",
      "payload": {"temperature": 95.5},
      "created_at": "2026-11-16T10:00:01Z"
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 1
}



total — количество записей, соответствующих фильтрам, без учёта LIMIT и OFFSET.