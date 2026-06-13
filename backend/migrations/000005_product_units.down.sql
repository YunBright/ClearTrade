-- 000005_product_units.down.sql
-- 回滚:删 base_quantity 列、删 base 唯一索引、把四个过账函数恢复到 000002 版本(读 quantity)。

DROP INDEX IF EXISTS uq_product_unit_one_base;

ALTER TABLE doc_line DROP COLUMN IF EXISTS base_quantity;

-- 还原四个过账函数为 000002_functions.up.sql 中的原始体(读 v_line.quantity)
CREATE OR REPLACE FUNCTION fn_post_purchase_in(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_old_qty    NUMERIC(18,4);
    v_old_cost   NUMERIC(18,4);
    v_new_cost   NUMERIC(18,4);
    v_total_in   NUMERIC(18,2);
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'PO';
    IF NOT FOUND THEN RAISE EXCEPTION '采购收货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账，不能重复过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        SELECT quantity, cost_price
          INTO v_old_qty, v_old_cost
          FROM stock_balance
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'')       = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01')
               = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01')
               = COALESCE(v_line.expire_date, DATE '1900-01-01')
         FOR UPDATE;

        IF v_old_qty IS NULL THEN
            v_old_qty  := 0;
            v_old_cost := 0;
        END IF;

        IF v_old_qty + v_line.quantity = 0 THEN
            v_new_cost := 0;
        ELSE
            v_new_cost := ROUND(
                (v_old_cost * v_old_qty + v_line.unit_price * v_line.quantity)
                / (v_old_qty + v_line.quantity), 4);
        END IF;

        INSERT INTO stock_balance(product_id, warehouse_id, batch_no, production_date, expire_date,
                                  quantity, cost_price, total_cost)
        VALUES (v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                v_old_qty + v_line.quantity, v_new_cost,
                (v_old_qty + v_line.quantity) * v_new_cost)
        ON CONFLICT (product_id, warehouse_id, batch_no, production_date, expire_date)
        DO UPDATE SET
            quantity   = stock_balance.quantity + v_line.quantity,
            cost_price = v_new_cost,
            total_cost = (stock_balance.quantity + v_line.quantity) * v_new_cost,
            updated_at = now();

        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'PURCHASE_IN', 'PO', v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                v_line.quantity, v_line.unit_id, v_new_cost,
                v_line.quantity * v_new_cost, v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    IF COALESCE(v_doc.payment_method, '') NOT IN ('现金', '') THEN
        SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_in FROM doc_line WHERE doc_id = p_doc_id;
        INSERT INTO ap_ledger(supplier_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                              debit_amount, credit_amount, balance, operator_id, remark)
        VALUES (v_doc.party_id, v_doc.biz_date, 'PURCHASE', 'PO', v_doc.id, v_doc.doc_no,
                0, v_total_in, v_total_in, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_post_sale_out(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_remaining  NUMERIC(18,4);
    v_balance    RECORD;
    v_take_qty   NUMERIC(18,4);
    v_take_cost  NUMERIC(18,4);
    v_total_cost NUMERIC(18,4) := 0;
    v_unit_cost  NUMERIC(18,4);
    v_total_out  NUMERIC(18,2);
    v_allow_neg  BOOLEAN;
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type IN ('SO','CS');
    IF NOT FOUND THEN RAISE EXCEPTION '销货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    SELECT COALESCE(BOOL(option_value), FALSE) INTO v_allow_neg
    FROM sys_option WHERE option_key = 'ALLOW_NEGATIVE_STOCK';

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        v_remaining := v_line.quantity;
        v_total_cost := 0;

        IF v_line.batch_no IS NOT NULL AND v_line.batch_no <> '' THEN
            UPDATE stock_balance
               SET quantity   = quantity - v_remaining,
                   total_cost = (quantity - v_remaining) * cost_price,
                   updated_at = now()
             WHERE product_id   = v_line.product_id
               AND warehouse_id = v_doc.warehouse_id
               AND batch_no     = v_line.batch_no
               AND COALESCE(production_date, DATE '1900-01-01')
                   = COALESCE(v_line.production_date, DATE '1900-01-01')
               AND COALESCE(expire_date, DATE '1900-01-01')
                   = COALESCE(v_line.expire_date, DATE '1900-01-01')
            RETURNING cost_price INTO v_take_cost;

            IF v_take_cost IS NULL THEN
                IF NOT v_allow_neg THEN
                    RAISE EXCEPTION '商品 % 批次 % 库存不足', v_line.product_code, v_line.batch_no;
                END IF;
                v_take_cost := 0;
            END IF;
            v_total_cost := v_remaining * v_take_cost;
        ELSE
            FOR v_balance IN
                SELECT * FROM stock_balance
                 WHERE product_id   = v_line.product_id
                   AND warehouse_id = v_doc.warehouse_id
                   AND quantity     > 0
                 ORDER BY COALESCE(production_date, DATE '1900-01-01') ASC, id ASC
                 FOR UPDATE
            LOOP
                EXIT WHEN v_remaining <= 0;
                v_take_qty  := LEAST(v_remaining, v_balance.quantity);
                UPDATE stock_balance
                   SET quantity   = quantity - v_take_qty,
                       total_cost = (quantity - v_take_qty) * cost_price,
                       updated_at = now()
                 WHERE id = v_balance.id;
                v_total_cost := v_total_cost + v_take_qty * v_balance.cost_price;
                v_remaining  := v_remaining - v_take_qty;
            END LOOP;

            IF v_remaining > 0 AND NOT v_allow_neg THEN
                RAISE EXCEPTION '商品 % 库存不足（缺 %）', v_line.product_code, v_remaining;
            END IF;
        END IF;

        v_unit_cost := CASE WHEN v_line.quantity > 0
                            THEN ROUND(v_total_cost / v_line.quantity, 4)
                            ELSE 0 END;

        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, sale_price,
                                   biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'SALE_OUT', v_doc.doc_type, v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                -v_line.quantity, v_line.unit_id, v_unit_cost, -v_total_cost, v_line.unit_price,
                v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_out FROM doc_line WHERE doc_id = p_doc_id;

    IF v_doc.doc_type = 'SO' THEN
        INSERT INTO ar_ledger(customer_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                              debit_amount, credit_amount, balance, operator_id, remark)
        VALUES (v_doc.party_id, v_doc.biz_date, 'SALE', 'SO', v_doc.id, v_doc.doc_no,
                v_total_out, 0, v_total_out, v_doc.operator_id, v_doc.summary);
    ELSE
        INSERT INTO receipt(receipt_no, biz_date, accounting_period, customer_id, amount,
                            payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no,
                            operator_id, summary)
        VALUES (fn_next_receipt_no(v_doc.biz_date), v_doc.biz_date, v_doc.accounting_period,
                v_doc.party_id, v_total_out, v_doc.payment_method, v_doc.payment_account,
                'CS', v_doc.id, v_doc.doc_no, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_post_purchase_return(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_old_qty    NUMERIC(18,4);
    v_old_cost   NUMERIC(18,4);
    v_total_ret  NUMERIC(18,2);
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'CT';
    IF NOT FOUND THEN RAISE EXCEPTION '采购退货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        SELECT quantity, cost_price INTO v_old_qty, v_old_cost
          FROM stock_balance
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01')
         FOR UPDATE;

        IF v_old_qty IS NULL THEN v_old_qty := 0; v_old_cost := 0; END IF;

        UPDATE stock_balance
           SET quantity   = quantity - v_line.quantity,
               total_cost = (quantity - v_line.quantity) * cost_price,
               updated_at = now()
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01');

        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'PURCHASE_RETURN', 'CT', v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                -v_line.quantity, v_line.unit_id, v_old_cost,
                -v_line.quantity * v_old_cost, v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_ret FROM doc_line WHERE doc_id = p_doc_id;

    INSERT INTO ap_ledger(supplier_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                          debit_amount, credit_amount, balance, operator_id, remark)
    VALUES (v_doc.party_id, v_doc.biz_date, 'RETURN', 'CT', v_doc.id, v_doc.doc_no,
            v_total_ret, 0, -v_total_ret, v_doc.operator_id, v_doc.summary);

    IF v_doc.payment_method = '现金' THEN
        INSERT INTO payment(payment_no, biz_date, accounting_period, supplier_id, amount,
                            payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no,
                            operator_id, summary)
        VALUES (fn_next_payment_no(v_doc.biz_date), v_doc.biz_date, v_doc.accounting_period,
                v_doc.party_id, v_total_ret, v_doc.payment_method, v_doc.payment_account,
                'CT', v_doc.id, v_doc.doc_no, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_post_sale_return(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_old_qty    NUMERIC(18,4);
    v_old_cost   NUMERIC(18,4);
    v_total_ret  NUMERIC(18,2);
    v_ref_mv     BIGINT;
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'ST';
    IF NOT FOUND THEN RAISE EXCEPTION '销货退货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        IF v_line.source_line_id IS NOT NULL THEN
            SELECT cost_price, id INTO v_old_cost, v_ref_mv
              FROM stock_movement
             WHERE source_type = 'SO' AND source_id = (
                       SELECT doc_id FROM doc_line WHERE id = v_line.source_line_id)
               AND product_id = v_line.product_id
               AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
             ORDER BY id DESC LIMIT 1;
        END IF;

        IF v_old_cost IS NULL THEN
            SELECT cost_price INTO v_old_cost FROM stock_balance
             WHERE product_id   = v_line.product_id
               AND warehouse_id = v_doc.warehouse_id
               AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
             LIMIT 1;
        END IF;
        IF v_old_cost IS NULL THEN v_old_cost := 0; END IF;

        SELECT quantity INTO v_old_qty FROM stock_balance
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01')
         FOR UPDATE;

        IF v_old_qty IS NULL THEN v_old_qty := 0; END IF;

        UPDATE stock_balance
           SET quantity   = quantity + v_line.quantity,
               total_cost = (quantity + v_line.quantity) * v_old_cost,
               updated_at = now()
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01');

        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, ref_movement_id,
                                   biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'SALE_RETURN', 'ST', v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                v_line.quantity, v_line.unit_id, v_old_cost,
                v_line.quantity * v_old_cost, v_ref_mv,
                v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_ret FROM doc_line WHERE doc_id = p_doc_id;

    INSERT INTO ar_ledger(customer_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                          debit_amount, credit_amount, balance, operator_id, remark)
    VALUES (v_doc.party_id, v_doc.biz_date, 'RETURN', 'ST', v_doc.id, v_doc.doc_no,
            0, v_total_ret, -v_total_ret, v_doc.operator_id, v_doc.summary);

    IF v_doc.payment_method = '现金' THEN
        INSERT INTO receipt(receipt_no, biz_date, accounting_period, customer_id, amount,
                            payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no,
                            operator_id, summary)
        VALUES (fn_next_receipt_no(v_doc.biz_date), v_doc.biz_date, v_doc.accounting_period,
                v_doc.party_id, v_total_ret, v_doc.payment_method, v_doc.payment_account,
                'ST', v_doc.id, v_doc.doc_no, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;
