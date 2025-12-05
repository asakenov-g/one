-- +goose Up
INSERT INTO orders (id, user_id, amount) VALUES
                                             (1, 1, 100),
                                             (2, 2, 150);

-- +goose Down
DELETE FROM orders WHERE id IN (1,2);
