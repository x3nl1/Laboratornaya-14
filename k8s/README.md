# Развёртывание в Kubernetes (minikube/k3s)

Манифесты для задания №5 повышенного уровня.

## Что внутри

| Файл | Назначение |
|------|------------|
| `namespace.yaml`            | Namespace `lab14` |
| `etcd.yaml`                 | StatefulSet etcd для координации шардов |
| `collector-deployment.yaml` | Deployment Go-сборщика (2 реплики на старте) |
| `collector-hpa.yaml`        | HorizontalPodAutoscaler по CPU (70%) и памяти (80%) |

## Сборка образа и применение манифестов

```powershell
# 1. Старт minikube с metrics-server (нужен для HPA).
minikube start --driver=docker
minikube addons enable metrics-server

# 2. Сборка образа внутри docker-daemon minikube.
minikube docker-env | Invoke-Expression
docker build -t lab14-collector:dev -f docker/Dockerfile.collector .

# 3. Применение манифестов.
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/etcd.yaml
kubectl apply -f k8s/collector-deployment.yaml
kubectl apply -f k8s/collector-hpa.yaml

# 4. Проверка.
kubectl get pods -n lab14 -w
kubectl get hpa -n lab14
```

## Проверка автоскалирования

```powershell
# Сгенерировать нагрузку: уменьшить tick, чтобы CPU повысился.
kubectl set args deployment/collector -n lab14 collector=collector --tick=20ms

# Через ~30 секунд HPA добавит поды (до maxReplicas=6).
kubectl get hpa -n lab14 collector --watch
```

## Почему так

* `requests`/`limits` обязательны — HPA не работает без них (это первая
  типичная ошибка при настройке автоскалирования).
* Используется HPA `autoscaling/v2`, а не устаревший `v1` — он умеет
  множественные метрики (`CPU` и `memory` вместе).
* `behavior.scaleDown.stabilizationWindowSeconds: 120` — два минуты, чтобы
  не было «качелей» при кратковременных скачках.
