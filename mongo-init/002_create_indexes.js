db = db.getSiblingDB("one");

// Индекс для быстрого поиска по email
db.users.createIndex({ email: 1 }, { unique: true });

// Индекс для связи orders с пользователями
db.orders.createIndex({ user_id: 1 });

print("Indexes created!");
