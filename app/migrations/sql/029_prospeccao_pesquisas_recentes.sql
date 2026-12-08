-- Prospecção: últimas pesquisas de cada usuário (cartão "minha última
-- pesquisa" da tela inicial). Guarda os 5 filtros mais recentes por pessoa,
-- com o total encontrado e quando a pesquisa foi feita; repetir o mesmo
-- filtro só atualiza a linha existente (chave = hash de filtros + ordem).
CREATE TABLE IF NOT EXISTS prospeccao_pesquisas_recentes (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    chave         VARCHAR(64) NOT NULL,
    filtros       JSONB       NOT NULL DEFAULT '{}'::jsonb,
    ordem         VARCHAR(20) NOT NULL DEFAULT 'relevancia',
    total         INT,
    total_modo    VARCHAR(20) NOT NULL DEFAULT '',
    resumo        VARCHAR(200) NOT NULL DEFAULT '',          -- "Restaurantes · Fortaleza/CE"
    acao          VARCHAR(10) NOT NULL DEFAULT 'previa',     -- previa | lista
    pesquisada_em TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, chave)
);
CREATE INDEX IF NOT EXISTS idx_prospeccao_pesquisas_recentes_user
    ON prospeccao_pesquisas_recentes (user_id, pesquisada_em DESC, id DESC);
