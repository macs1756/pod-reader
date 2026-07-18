# Pods Reader — Kubernetes

Образ: `macs1756/pods-reader`

Застосунок читає список подів через Kubernetes API, використовуючи **ServiceAccount** (in-cluster config).

## Що в папці

| Файл | Опис |
|------|------|
| `serviceaccount.yaml` | ServiceAccount `pods-reader` |
| `rbac.yaml` | ClusterRole + ClusterRoleBinding: `get`/`list`/`watch` на `pods` |
| `deployment.yaml` | Deployment з образом і прив’язкою SA |
| `service.yaml` | NodePort Service (порт **30080**) |

## Деплой

```bash
kubectl apply -f k8s/
```

Перевірка:

```bash
kubectl get pods,svc,sa -l app=pods-reader
kubectl logs -l app=pods-reader
```

## Відкрити в браузері

На **minikube** `localhost:30080` не працює — NodePort слухає IP ноди всередині VM.

Найпростіше — port-forward:

```bash
kubectl port-forward svc/pods-reader 8080:80
```

Далі: http://localhost:8080

Або через minikube (відкриє правильний URL):

```bash
minikube service pods-reader
```

Перевірити URL без браузера:

```bash
minikube service pods-reader --url
```

## Права ServiceAccount

`pods-reader` має ClusterRole з доступом лише до читання подів:

- `get`, `list`, `watch` на ресурс `pods`

Без цих прав застосунок поверне помилку API при відкритті сторінки.

## Оновлення образу

```bash
kubectl rollout restart deployment/pods-reader
kubectl rollout status deployment/pods-reader
```

## Видалення

```bash
kubectl delete -f k8s/
```
