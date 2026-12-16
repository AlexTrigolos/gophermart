ALTER TABLE withdrawals
    ADD CONSTRAINT withdrawals_order_id_fkey
    FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE;
