# Теоретическая часть — взаимодействие сервисов при создании заказов

В рамках ДЗ были рассмотрены три стиля взаимодействия между сервисами **User**, **Billing**, **Order** и **Notification**.  
Для каждого стиля спроектирована **sequence-диаграмма** и описан **IDL (OpenAPI / AsyncAPI)**.

---

### 1. Только HTTP-взаимодействие (синхронная оркестрация)

**Файл диаграммы:** [`diagrams/http-seq.mmd`](./diagrams/http-seq.mmd)  
**IDL:** [`idl/http-only.openapi.yaml`](./idl/http-only.openapi.yaml)

**Описание:**
- Все сервисы общаются напрямую по HTTP REST.
- `User` при создании пользователя вызывает `Billing` для создания счёта.
- `Order` вызывает `Billing` для списания денег и `Notification` для сохранения письма.
- `Notification` хранит письма в своей БД и отдаёт их через `/notifications`.

**Плюсы:**
- Просто реализовать и отладить локально.
- Явная последовательность операций.
- Подходит для учебного стенда и сдачи лабораторной работы.

**Минусы:**
- Сильная связанность между сервисами.
- Потенциальные блокировки при увеличении количества заказов (цепочка HTTP-вызовов).

---

### 2. Событийное взаимодействие (HTTP + брокер только для уведомлений)

**Файл диаграммы:** [`diagrams/evented-notifications-seq.mmd`](./diagrams/evented-notifications-seq.mmd)  
**IDL:** [`idl/evented-notifications.openapi.yaml`](./idl/evented-notifications.openapi.yaml)  
**AsyncAPI:** [`idl/evented-notifications.asyncapi.yaml`](./idl/evented-notifications.asyncapi.yaml)

**Описание:**
- Вся бизнес-логика остаётся синхронной, кроме уведомлений.
- `Order` после оплаты публикует событие `NotificationRequested` в брокер Kafka.
- `Notification` подписывается на этот топик и сохраняет письмо.

**Плюсы:**
- Уменьшает связность: `Order` не зависит от доступности `Notification`.
- Позволяет масштабировать рассылку уведомлений отдельно.

**Минусы:**
- Всё ещё остаётся синхронный вызов `Billing`.
- Появляется дополнительная инфраструктура (Kafka).

---

### 3. Event Collaboration (хореография через брокер + outbox-паттерн)

**Файл диаграммы:** [`diagrams/event-collab-seq.mmd`](./diagrams/event-collab-seq.mmd)  
**IDL:** [`idl/event-collab.openapi.yaml`](./idl/event-collab.openapi.yaml)  
**AsyncAPI:** [`idl/event-collab.asyncapi.yaml`](./idl/event-collab.asyncapi.yaml)

**Описание:**
- Все взаимодействия выполняются через события.
- `User` публикует `UserCreated`, `Billing` реагирует и открывает счёт.
- `Order` публикует `OrderCreated`, `Billing` списывает и публикует `PaymentSucceeded`/`PaymentFailed`.
- `Order` слушает результат и публикует `NotificationRequested`.
- `Notification` сохраняет письма.
- Для атомарности используется **outbox-паттерн**: событие и изменение состояния пишутся в одной транзакции.

**Плюсы:**
- Низкая связанность сервисов.
- Расширяемость (новые потребители событий можно добавлять без изменений в коде).
- Масштабируемость под реальную продакшн-нагрузку.

**Минусы:**
- Сложнее отладка.
- Появляется необходимость в брокере и фоновых паблишерах из outbox.

---

### Для реализации выбрана **HTTP-оркестрация**

Для практической части выбрана **модель 1 (HTTP-only)**, потому что:

1. **Соответствует целям учебного задания.**
   В задании не требуется устойчивость к сбоям или масштабируемость, а только демонстрация последовательного взаимодействия сервисов.
2. **Проще развернуть и проверить локально.**
   HTTP-вариант запускается полностью через `docker-compose` без внешних зависимостей (Kafka, Zookeeper, etc.).
3. **Полностью покрывается Postman-тестами.**
   Все шаги сценария — создание пользователя, пополнение, заказ, проверка баланса и нотификаций — реализованы синхронно и предсказуемо.
4. **Соответствует принципу минимального жизнеспособного решения (MVP).**
   Для сдачи практической части важно показать рабочий end-to-end сценарий; HTTP-оркестрация делает это с минимальными усилиями.

В реальной системе или продакшн-версии логичнее перейти к варианту 3 (Event Collaboration с брокером и outbox), который лучше масштабируется и обеспечивает независимость сервисов.

---

# Практическая часть: Stream HW (Go) — Orders/Billing/Notifications

## Namespace для установки
**arch-homework**

## Вариант взаимодействия
Для практики — простой HTTP-оркестратор: `order` синхронно дергает `billing` и `notification`.

---

## Быстрый старт (Docker Compose, локально)

```bash
# Добавление хоста
echo "127.0.0.1 arch.homework" | sudo tee -a /etc/hosts

# Сборка
docker compose up --build

# Прогон Postman через Newman
newman run postman/stream_homework.json   --env-var baseUrl=http://arch.homework   --verbose
```

---

## Установка в Kubernetes через Helm

> Требуются установленный Ingress Controller (например, `ingress-nginx`) и кластер kind/minikube.

### 0) Namespace
```bash
kubectl create namespace arch-homework
```

### 1) Ingress Controller
```bash
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm upgrade --install ingress-nginx ingress-nginx/ingress-nginx -n ingress-nginx --create-namespace
```

### 2) Сборка образов и загрузка в кластер

**minikube:**
```bash
eval $(minikube docker-env)
docker build -t archhw/user:local services/user
docker build -t archhw/billing:local services/billing
docker build -t archhw/notification:local services/notification
docker build -t archhw/order:local services/order
```

**kind:**
```bash
# имя кластера поправить при необходимости
KIND_CLUSTER=kind
docker build -t archhw/user:local services/user
docker build -t archhw/billing:local services/billing
docker build -t archhw/notification:local services/notification
docker build -t archhw/order:local services/order

kind load docker-image archhw/user:local --name $KIND_CLUSTER
kind load docker-image archhw/billing:local --name $KIND_CLUSTER
kind load docker-image archhw/notification:local --name $KIND_CLUSTER
kind load docker-image archhw/order:local --name $KIND_CLUSTER
```

### 3) Установка Helm-чарта
```bash
helm upgrade --install arch-services ./helm/arch-services   -n arch-homework   --set ingress.host=arch.homework
```

### 4) Пропиши host на локальную машину (если через NodePort/port-forward не пользуешься)
```bash
# для minikube
echo "$(minikube ip) arch.homework" | sudo tee -a /etc/hosts
```

### 5) Проверка
```bash
newman run postman/stream_homework.json   --env-var baseUrl=http://arch.homework   --verbose
```

---

## Эндпоинты

- `POST /users` → создаёт пользователя и синхронно создаёт аккаунт в Billing.
- `POST /billing/deposit` → пополнение баланса.
- `GET /billing/accounts/{user_id}` → получить баланс.
- `POST /orders` → попытка списания и отправка письма (счастья/горя) через Notification.
- `GET /notifications?user_id=...` → список сообщений.

Все пути доступны через Ingress-хост **arch.homework**.


---

## Структура проекта

```
stream-hw/
├─ docker-compose.yml                         # Локальный запуск всех сервисов и nginx-gateway
├─ gateway/
│  └─ nginx.conf                              # Конфиг обратного прокси nginx для arch.homework
│
├─ postman/
│  └─ stream_homework.json                    # Коллекция Postman с тестами (newman run ...)
│
├─ diagrams/                                  # Sequence-диаграммы (Mermaid + PNG)
│  ├─ http-seq.mmd                            # HTTP-оркестрация (вариант 1)
│  ├─ http-seq.png                            # HTTP-оркестрация (вариант 1)
│  ├─ evented-notifications-seq.mmd           # Событийное взаимодействие с использование брокера сообщений для нотификаций (вариант 2)
│  ├─ evented-notifications-seq.png           # Событийное взаимодействие с использование брокера сообщений для нотификаций (вариант 2)
│  ├─ event-collab-seq.mmd                    # Event Collaboration + outbox (вариант 3)
│  └─ event-collab-seq.png                    # Event Collaboration + outbox (вариант 3)
│
├─ idl/                                       # IDL-описания API (OpenAPI / AsyncAPI)
│  ├─ http-only.openapi.yaml                  # Полный OpenAPI для HTTP-оркестрации
│  ├─ evented-notifications.openapi.yaml      # HTTP-часть для событийного варианта (уведомления)
│  ├─ evented-notifications.asyncapi.yaml     # AsyncAPI топика notifications (Kafka)
│  ├─ event-collab.openapi.yaml               # HTTP-фасад для Event Collaboration
│  └─ event-collab.asyncapi.yaml              # Полный AsyncAPI со всеми доменными событиями
│
├─ services/                                  # Исходный код микросервисов на Go
│  ├─ user/                                   # User Service — создаёт пользователя и аккаунт в Billing
│  ├─ billing/                                # Billing Service — пополнение, списание, баланс
│  ├─ order/                                  # Order Service — создаёт заказ, вызывает Billing и Notification
│  └─ notification/                           # Notification Service — сохраняет письма и отдаёт по API
│
└─ helm/                                      # Helm-чарт для деплоя в Kubernetes (namespace arch-homework)
   └─ arch-services/
      ├─ Chart.yaml                           # Метаданные чарта (название, версия, описание)
      ├─ values.yaml                          # Настройки образов, портов и Ingress
      └─ templates/
         ├─ deploy.yaml                       # Шаблон Deployment и Service для каждого микросервиса
         └─ ingress.yaml                      # Ingress с маршрутизацией arch.homework → сервисы

```
