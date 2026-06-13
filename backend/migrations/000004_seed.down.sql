-- 000004_seed.down.sql
-- 不真正清空业务数据（清空可能破坏外键引用），仅关闭当前期间
UPDATE sys_period SET is_current = FALSE WHERE is_current = TRUE;
DELETE FROM sys_user WHERE username = 'admin';
DELETE FROM employee WHERE code = '0001';
DELETE FROM product_category WHERE code IN ('CAT001','CAT002','CAT003');
DELETE FROM sys_option;
DELETE FROM sys_number_rule;
DELETE FROM sys_period;
DELETE FROM sys_account;
DELETE FROM warehouse;
DELETE FROM branch;
DELETE FROM unit WHERE code IN ('PCS','BAG','BOX','BTL','JIN','HE','TI','ZHA','DAI','GE');
