-- 000006_prompt_sets.up.sql
-- 商品图提示词组织器：用户保存的提示词集合
CREATE TABLE tools_prompt_set (
    id           BIGSERIAL    PRIMARY KEY,
    name         VARCHAR(100) NOT NULL,
    items        JSONB        NOT NULL DEFAULT '[]'::jsonb,
    enabled      BOOLEAN      NOT NULL DEFAULT TRUE,
    created_by   BIGINT       REFERENCES sys_user(id),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE tools_prompt_set IS '商品图提示词集合（用户保存的）';
CREATE INDEX idx_prompt_set_updated_at ON tools_prompt_set(updated_at DESC);
