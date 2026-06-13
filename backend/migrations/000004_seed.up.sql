-- ============================================================================
-- 种子数据：开箱即用
-- 000004_seed.up.sql
-- ============================================================================
-- 所有 INSERT 都用 ON CONFLICT DO NOTHING，幂等
-- ============================================================================

-- 单位（食品批发常用）
INSERT INTO unit (code, name, is_base) VALUES
    ('PCS', '件',  FALSE),
    ('BAG', '包',  FALSE),
    ('BOX', '箱',  FALSE),
    ('BTL', '瓶',  FALSE),
    ('JIN', '斤',  TRUE),
    ('HE',  '盒',  FALSE),
    ('TI',  '提',  FALSE),
    ('ZHA', '扎',  FALSE),
    ('DAI', '袋',  FALSE),
    ('GE',  '个',  FALSE)
ON CONFLICT (code) DO NOTHING;

-- 分支机构
INSERT INTO branch (code, name, is_head, address, phone) VALUES
    ('HQ', '总部', TRUE, '总部地址', '010-00000000')
ON CONFLICT (code) DO NOTHING;

-- 仓库
INSERT INTO warehouse (code, name, is_default, branch_id)
SELECT 'WH001', '梨山仓', TRUE, b.id FROM branch b WHERE b.code = 'HQ'
ON CONFLICT (code) DO NOTHING;

INSERT INTO warehouse (code, name, is_default, branch_id)
SELECT 'WH002', '主仓', FALSE, b.id FROM branch b WHERE b.code = 'HQ'
ON CONFLICT (code) DO NOTHING;

-- 资金账户
INSERT INTO sys_account (code, name, account_type, bank_name, account_no) VALUES
    ('CASH',    '现金',   'CASH',  NULL,         NULL),
    ('BANK001', '基本户', 'BANK',  '工商银行',   '6222000000000000')
ON CONFLICT (code) DO NOTHING;

-- 会计期间（当前月，容器首次启动时填入）
DO $$
DECLARE
    v_period VARCHAR(7) := TO_CHAR(now(), 'YYYY-MM');
    v_start  DATE      := DATE_TRUNC('month', now())::DATE;
    v_end    DATE      := (DATE_TRUNC('month', now()) + INTERVAL '1 month - 1 day')::DATE;
BEGIN
    INSERT INTO sys_period (period, start_date, end_date, is_closed, is_current)
    VALUES (v_period, v_start, v_end, FALSE, TRUE)
    ON CONFLICT (period) DO UPDATE SET is_current = TRUE;

    UPDATE sys_period SET is_current = FALSE WHERE period <> v_period;
END $$;

-- 单据编号规则
-- 注意：SO 和 CS 都是销售类单据，原版速达共用 XK 前缀，但实现上两类型各有独立 sequence
-- 共享前缀会导致 doc_no 冲突（两者都拿同一序号），因此 CS 改用 XS 前缀
INSERT INTO sys_number_rule (doc_type, prefix, date_format, seq_length, branch_segment) VALUES
    ('SO',      'XK', 'YYYY-MM-DD', 4, '000'),
    ('CS',      'XS', 'YYYY-MM-DD', 4, '000'),
    ('ST',      'XT', 'YYYY-MM-DD', 4, '000'),
    ('PO',      'CG', 'YYYY-MM-DD', 4, '000'),
    ('CT',      'CT', 'YYYY-MM-DD', 4, '000'),
    ('RECEIPT', 'SK', 'YYYY-MM-DD', 4, '000'),
    ('PAYMENT', 'FK', 'YYYY-MM-DD', 4, '000')
ON CONFLICT (doc_type) DO NOTHING;

-- 系统选项
INSERT INTO sys_option (option_key, option_value, description) VALUES
    ('DEFAULT_DISCOUNT',      '100',         '整单默认折扣(100=不打折)'),
    ('DEFAULT_INVOICE_TYPE',  '收据',         '默认发票类型'),
    ('AUTO_POST_STOCK',       'true',         '单据保存后自动过账库存'),
    ('AUTO_POST_ARAP',        'true',         '单据保存后自动过账应收应付'),
    ('COST_METHOD',           '移动加权法',    '成本核算方法'),
    ('ALLOW_NEGATIVE_STOCK',  'false',        '是否允许负库存出库'),
    ('BLOCK_CREDIT_EXCEED',   'true',         '销售时超额是否阻塞（false=仅警告）')
ON CONFLICT (option_key) DO NOTHING;

-- 默认商品分类（一级）
INSERT INTO product_category (code, name, parent_id, is_leaf) VALUES
    ('CAT001', '食品',    NULL, FALSE),
    ('CAT002', '日用品',  NULL, FALSE),
    ('CAT003', '其他',    NULL, TRUE)
ON CONFLICT (code) DO NOTHING;

-- 管理员员工 + 系统用户（密码 admin123，bcrypt cost=10）
-- bcrypt 哈希：$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy
DO $$
DECLARE
    v_branch_id BIGINT;
    v_emp_id    BIGINT;
BEGIN
    SELECT id INTO v_branch_id FROM branch WHERE code = 'HQ';
    IF v_branch_id IS NULL THEN RETURN; END IF;

    INSERT INTO employee (code, name, gender, category, branch_id, is_salesman, mobile)
    VALUES ('0001', '系统管理员', 'M', '管理员', v_branch_id, FALSE, '13800000000')
    ON CONFLICT (code) DO NOTHING
    RETURNING id INTO v_emp_id;

    IF v_emp_id IS NULL THEN
        SELECT id INTO v_emp_id FROM employee WHERE code = '0001';
    END IF;

    INSERT INTO sys_user (employee_id, username, password_hash, role)
    VALUES (v_emp_id, 'admin',
            '$2a$10$b5UXmFawj9ferLEqp1ZnXOBfQXlNe.sXcTiOhDhBaX.NxoJgjF6zG',
            'admin')
    ON CONFLICT (username) DO NOTHING;
END $$;
