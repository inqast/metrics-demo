# Go Metrics Demo

## Компоненты

### 1. Go Service
- **HTTP API** для приема метрик
- **Rolling Average** для сглаживания (окно 50 событий)
- **Z-Score** для детекции аномалий (threshold = 2.0)
- **Redis** для кэширования
- **Prometheus** метрики

### 2. Endpoints

- `POST /metrics-data` - прием метрик
- `GET /analyze` - получение аналитики
- `GET /stats` - общая статистика
- `GET /health` - health check
- `GET /metrics` - Prometheus метрики

### 3. Метрики

Формат входных данных:
```json
{
  "timestamp": 1766976884,
  "cpu": 48.5,
  "rps": 205.1,
  "memory": 45.3,
  "latency": 4.1
}
```

## Cтарт

```bash
minikube start --cpus=2 --memory=2g

minikube addons enable ingress

docker build -t go-service:v1.0 .

kubectl apply -f k8s
kubectl apply -f k8s/monitoring

```

## Переменные окружения

- `SERVER_PORT` - порт сервера
- `REDIS_ADDR` - адрес Redis
- `REDIS_PASSWORD` - пароль Redis


## Нагрузочное тестирование

```bash
cd demo
locust -f locustfile.py --host=http://localhost:8080
```

## Алгоритмы аналитики

### Rolling Average
Скользящее среднее по окну из 50 последних значений:
```
avg = (sum of last 50 values) / 50
```

### Z-Score для аномалий
```
z-score = (value - mean) / stdDev
anomaly if |z-score| > 2.0
```

## Мониторинг

### Prometheus метрики

- `http_requests_total` - общее количество запросов
- `http_request_duration_seconds` - latency запросов
- `anomalies_detected_total` - количество обнаруженных аномалий
- `metrics_rolling_average` - текущее скользящее среднее
- `active_connections` - активные соединения

