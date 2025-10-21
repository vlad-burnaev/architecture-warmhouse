# Задание 1. Анализ и планирование

### 1. Описание функциональности монолитного приложения

**Управление отоплением:**

- Пользователи могут:
	включать и выключать отопление
	выставлять желаемую температуру
- Система поддерживает ограниченный набор совместимых устройств

**Мониторинг температуры:**

- Пользователи могут просматривать температуру в комнатах, где установлены датчики
- Система поддерживает ограниченный набор совместимых устройств

### 2. Анализ архитектуры монолитного приложения

1. Монолит на Golang
2. БД - PostgreSQL
	2.1. Класс по работе с СУБД (DB) описан в db.go
	2.2. Инициализация описана в init.sql
	2.3. Нет миграций и версионирования
	2.4. Нет слоя доступа к данным. Сервисы напрямую обращаются к БД.
3. В main.go инициализируется приложение
	3.1. подтягиваются переменные окружения
	3.2. поднимается база PG
    3.3. создается temperature сервис
	3.4. создается API неймспейс
	3.5. регистрируются роуты для датчиков
	3.6. регистрируются healhcheck роут
    3.7. запускается приложение
    3.8. задается логика остановки сервиса
	3.9. как следствие - слишком много логики в одном файле
4. За получение температур с датчиков отвечает TemperatureService
	4.1. Ходит по HTTP во внешний сервис
	4.2. Предоставляет методы получения температуры датчика по ID и location
5. За работу с датчиками отвечает SensorHandler
	4.1. Является api-handler-ом, а не отдельным сервисом
	4.2. Использует DB
	4.3. Взаимодействует с TemperatureService для получения температур с датчиков
	4.4. Предоставляет REST API
5. Приложение запускается в Docker-контейнере
6. Взаимодействие с приложением синхронное


### 3. Определение доменов и границы контекстов

Warmhouse - система управления умным домом. Система включает в себя приложение, предоставляющее WEB интерфейс управления датчиками в доме.

- Домен: Управление устройствами
	- поддомен: управление датчиками температур
		- контекст: получение текущих значений температур
	- поддомен: управление отоплением
		- контекст: назначение желаемых значений температур

### 4. Проблемы монолитного решения

1. Нет миграций и версионирования БД
2. Нет авторизации для пользователей
3. Упадет все приложение, если будет ошибка в одной его частей
4. При развертывании новой версии требуется полная остановка приложения
5. Масштабируемость ограничена, так как монолит сложно масштабировать по частям
6. Нарушение Single Resposibility в db.go, main.go
7. Отсутствует валидация параметров в CRUD API датчиков
8. Отсутствует абстракция на разные типы датчиков
9. Все данные в одной БД
10. Нет кеширования, что при росте нагрузки может снизить скорость работы API
11. В GetSensors на каждый датчик делается отдельный HTTP запрос

### 5. Визуализация контекста системы — диаграмма С4

```markdown
[Context diagram](./apps/diagrams/context/Warmhouse_Context.puml)
```

# Задание 2. Проектирование микросервисной архитектуры

**Диаграмма контейнеров (Containers)**

```markdown
[Container diagram](./apps/diagrams/container/Warmhouse_Container.puml)
```

**Диаграмма компонентов (Components)**

```markdown
[API Gateway Component diagram](./apps/diagrams/component/Warmhouse_Component_APIGateway.puml)
[Device Service Component diagram](./apps/diagrams/component/Warmhouse_Component_DeviceService.puml)
[User Service Component diagram](./apps/diagrams/component/Warmhouse_Component_UserService.puml)
[Products Service Component diagram](./apps/diagrams/component/Warmhouse_Component_ProductsService.puml)
```

**Диаграмма кода (Code)**

```markdown
[Sensor Handler Code diagram](./apps/diagrams/code/Warmhouse_Code_SensorHandler.puml)
[Temperature Service Code diagram](./apps/diagrams/code/Warmhouse_Code_TemperatureService.puml)
```

# Задание 3. Разработка ER-диаграммы

```markdown
[Entity Relation diagram](./apps/diagrams/entities/Entity_relations.puml)
```

# Задание 4. Создание и документирование API

### 1. Тип API

Для взаимодействия с клиентами и между микросервисами используется REST API (HTTP/JSON)

Преимущества:
1. Поддерживается всеми браузерами и клиентами.
2. Можно тестировать через curl, Postman, браузер.
3. JSON удобен для чтения людьми.
4. HTTP кеш на уровне браузера и CDN.
5. Swagger/OpenAPI стандарты для документирования API.

### 2. Документация API

- [Device Service OpenAPI](./docs/api/device-service-openapi.yaml)
- [User Service OpenAPI](./docs/api/user-service-openapi.yaml)
- [Products Service OpenAPI](./docs/api/products-service-openapi.yaml)

# Задание 5. Работа с docker и docker-compose

Перейдите в apps.

Там находится приложение-монолит для работы с датчиками температуры. В README.md описано как запустить решение.

Вам нужно:

1) сделать простое приложение temperature-api на любом удобном для вас языке программирования, которое при запросе /temperature?location= будет отдавать рандомное значение температуры.

Locations - название комнаты, sensorId - идентификатор названия комнаты

```
	// If no location is provided, use a default based on sensor ID
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	// If no sensor ID is provided, generate one based on location
	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}
```

2) Приложение следует упаковать в Docker и добавить в docker-compose. Порт по умолчанию должен быть 8081

3) Кроме того для smart_home приложения требуется база данных - добавьте в docker-compose файл настройки для запуска postgres с указанием скрипта инициализации ./smart_home/init.sql

Для проверки можно использовать Postman коллекцию smarthome-api.postman_collection.json и вызвать:

- Create Sensor
- Get All Sensors

Должно при каждом вызове отображаться разное значение температуры

Ревьюер будет проверять точно так же.


