# shipment_customer_service
1.	Как запустить:
2.	docker-compose up
3.	Пример REST:
4.	curl -X POST http://localhost:8080/api/v1/shipments \
5.	  -H "Content-Type: application/json" \
6.	  -d '{"route":"ALMATY→ASTANA","price":120000,"customer":{"idn":"990101123456"}}'
7.
8.	curl http://localhost:8080/api/v1/shipments/<id>
9.	Где смотреть трассы:
      http://localhost:16686
      → виден trace цепочки:
      REST → shipment-service → gRPC → customer-service → DB
10.	Коротко (2–3 строки):
       как REST-запрос идёт через Envoy, gRPC — только внутри сети.
