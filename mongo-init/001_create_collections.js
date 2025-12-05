// Создаём коллекции для приложения
db = db.getSiblingDB("one");

db.createCollection("users");
db.createCollection("orders");

print("Collections created!");
