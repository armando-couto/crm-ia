-- Números de cada base posta em uso (uma linha por versão): alimentam GET
-- /v1/estatisticas, que compara a base em uso com a anterior. Gravada pela
-- carga depois da troca (carga.RegistrarBase); a amostra grava as suas com
-- esquema prospec_amostra.
CREATE TABLE bases (
    versao              TEXT          PRIMARY KEY,
    esquema             TEXT          NOT NULL,              -- prospec | prospec_amostra
    amostra             BOOLEAN       NOT NULL DEFAULT false,
    empresas_ativas     BIGINT        NOT NULL,
    socios              BIGINT        NOT NULL,
    empresas_com_divida BIGINT        NOT NULL,
    divida_total        NUMERIC(20,2) NOT NULL DEFAULT 0,
    referencia_cnpj     TEXT          NOT NULL DEFAULT '',
    referencia_pgfn     TEXT          NOT NULL DEFAULT '',
    referencia_regimes  TEXT          NOT NULL DEFAULT '',
    atualizada_em       TIMESTAMPTZ   NOT NULL,              -- construção da base
    registrada_em       TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX bases_esquema ON bases (esquema, atualizada_em DESC);
