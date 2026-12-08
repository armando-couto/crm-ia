package carga

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Histórico da dívida ativa: a cada trimestre da PGFN posto em uso, a dívida
// por CNPJ (total e inscrições) vira um retrato em pgfn.historico, e o
// trimestre entra em pgfn.trimestres. Os trimestres anteriores à primeira
// carga desta versão não são baixados de novo (a PGFN publica cada trimestre
// numa pasta própria, mas buscar o passado custaria vários GB e rodadas do
// downloader); o histórico começa pelo trimestre em uso e cresce a cada
// carga. Ficam os MaximoTrimestresPGFN mais recentes.
const MaximoTrimestresPGFN = 20

// GuardarHistoricoPGFN acrescenta ao histórico o trimestre de pgfn.divida
// (o de pgfn.meta), se ainda não estiver lá, e apaga os trimestres mais
// antigos que MaximoTrimestresPGFN. Idempotente: serve tanto para a carga de
// um trimestre novo quanto para a primeira subida desta versão, quando a
// dívida em uso ainda não tem retrato. db tem de ser uma conexão só (a
// gravação é uma transação aberta com BEGIN).
func GuardarHistoricoPGFN(ctx context.Context, db Executor) error {
	existe, err := tabelaExiste(ctx, db, EsquemaPGFN, "meta")
	if err != nil || !existe {
		return err
	}
	if existe, err = tabelaExiste(ctx, db, EsquemaPGFN, "divida"); err != nil || !existe {
		return err
	}
	var ref string
	if err := db.QueryRow(ctx, `SELECT referencia FROM pgfn.meta LIMIT 1`).Scan(&ref); errors.Is(err, pgx.ErrNoRows) || ref == "" {
		return nil
	} else if err != nil {
		return err
	}
	if err := executar(ctx, db,
		`CREATE TABLE IF NOT EXISTS pgfn.historico (referencia text NOT NULL, cnpj text NOT NULL, total numeric(18,2) NOT NULL,
  inscricoes int NOT NULL, PRIMARY KEY (cnpj, referencia))`,
		`CREATE TABLE IF NOT EXISTS pgfn.trimestres (referencia text PRIMARY KEY, devedores bigint NOT NULL, total numeric(20,2) NOT NULL,
  guardado_em timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	var guardado bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pgfn.trimestres WHERE referencia = $1)`, ref).Scan(&guardado); err != nil || guardado {
		return err
	}
	slog.Info("guardando o retrato da dívida ativa no histórico", "referencia", ref)
	if err := executar(ctx, db, `BEGIN`); err != nil {
		return err
	}
	comandos := []struct {
		sql  string
		args []any
	}{
		{`DELETE FROM pgfn.historico WHERE referencia = $1`, []any{ref}},
		{`INSERT INTO pgfn.historico (referencia, cnpj, total, inscricoes) SELECT $1, cnpj, coalesce(total, 0), coalesce(inscricoes, 0) FROM pgfn.divida`, []any{ref}},
		{`INSERT INTO pgfn.trimestres (referencia, devedores, total) SELECT $1, count(*), coalesce(sum(total), 0) FROM pgfn.divida`, []any{ref}},
		{fmt.Sprintf(`DELETE FROM pgfn.trimestres WHERE referencia NOT IN (SELECT referencia FROM pgfn.trimestres ORDER BY referencia DESC LIMIT %d)`, MaximoTrimestresPGFN), nil},
		{`DELETE FROM pgfn.historico WHERE referencia NOT IN (SELECT referencia FROM pgfn.trimestres)`, nil},
	}
	for _, c := range comandos {
		if _, err := db.Exec(ctx, c.sql, c.args...); err != nil {
			_, _ = db.Exec(context.WithoutCancel(ctx), `ROLLBACK`)
			return fmt.Errorf("histórico da dívida ativa: %w", err)
		}
	}
	return executar(ctx, db, `COMMIT`, `ANALYZE pgfn.historico`)
}

// historicoPGFN devolve as tabelas do histórico da dívida para a construção
// (vazias quando ainda não existem).
func historicoPGFN(ctx context.Context, db Executor) (historico, trimestres string, err error) {
	h, err := tabelaExiste(ctx, db, EsquemaPGFN, "historico")
	if err != nil || !h {
		return "", "", err
	}
	t, err := tabelaExiste(ctx, db, EsquemaPGFN, "trimestres")
	if err != nil || !t {
		return "", "", err
	}
	return EsquemaPGFN + ".historico", EsquemaPGFN + ".trimestres", nil
}

// RegistrarBase grava em "bases" (tabela de controle) os números da base em
// uso no esquema: empresas ativas, sócios, empresas com dívida e o total da
// dívida, com as referências. É de onde sai a variação de GET
// /v1/estatisticas. Idempotente (a versão é a chave); sem a tabela de
// controle (banco sem a migração) não faz nada.
func RegistrarBase(ctx context.Context, db Executor, esquema string) error {
	existe, err := tabelaExiste(ctx, db, "public", "bases")
	if err != nil || !existe {
		return err
	}
	if existe, err = tabelaExiste(ctx, db, esquema, "meta"); err != nil || !existe {
		return err
	}
	// meta de esquema anterior não tem divida_total: soma da tabela de dívida
	_, err = db.Exec(ctx, fmt.Sprintf(`INSERT INTO bases (versao, esquema, amostra, empresas_ativas, socios, empresas_com_divida, divida_total,
  referencia_cnpj, referencia_pgfn, referencia_regimes, atualizada_em)
SELECT m.versao, $1, m.amostra, m.empresas, m.socios, m.devedores,
       coalesce((to_jsonb(m)->>'divida_total')::numeric, (SELECT coalesce(sum(total), 0) FROM %[1]s.divida)),
       m.referencia_cnpj, m.referencia_pgfn, coalesce(to_jsonb(m)->>'referencia_regimes', ''), m.atualizada_em
FROM %[1]s.meta m
ON CONFLICT (versao) DO NOTHING`, esquema), esquema)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "42P01" {
		return nil // esquema sem a tabela de dívida (não deveria acontecer)
	}
	return err
}
