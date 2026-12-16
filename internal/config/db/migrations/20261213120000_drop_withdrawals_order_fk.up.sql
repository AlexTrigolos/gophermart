-- Заказ при списании — гипотетический номер нового заказа магазина,
-- он может отсутствовать в orders, поэтому FK на orders не нужен.
ALTER TABLE withdrawals DROP CONSTRAINT IF EXISTS withdrawals_order_id_fkey;
