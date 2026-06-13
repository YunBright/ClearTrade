-- 000002_functions.down.sql
DROP FUNCTION IF EXISTS fn_post_sale_return(BIGINT);
DROP FUNCTION IF EXISTS fn_post_purchase_return(BIGINT);
DROP FUNCTION IF EXISTS fn_post_sale_out(BIGINT);
DROP FUNCTION IF EXISTS fn_post_purchase_in(BIGINT);
DROP FUNCTION IF EXISTS fn_next_payment_no(DATE);
DROP FUNCTION IF EXISTS fn_next_receipt_no(DATE);
DROP FUNCTION IF EXISTS fn_next_mv_no();
DROP FUNCTION IF EXISTS fn_next_doc_no(VARCHAR, BIGINT, DATE);
