package busca

import (
	"context"
	"errors"
	"math"

	"github.com/jackc/pgx/v5"
)

// Estatisticas responde GET /v1/estatisticas: os números da base em uso
// (da meta, gravados na construção) e a variação contra a base anterior
// registrada na tabela de controle "bases". A base anterior de cada número
// é a mais recente com outra referência da fonte que o produz: empresas
// ativas e sócios comparam com a base de outro mês do CNPJ; empresas com
// dívida, com a de outro trimestre da PGFN. Assim uma reconstrução que só
// trocou a dívida (ou os regimes) não zera a variação das empresas.
func (s *Servico) Estatisticas(ctx context.Context) (Estatisticas, error) {
	cat, err := s.catalogoAtual(ctx)
	if err != nil {
		return Estatisticas{}, err
	}
	b := cat.base
	r := Estatisticas{
		EmpresasAtivas: b.Empresas, Socios: b.Socios, EmpresasComDivida: b.Devedores,
		ReferenciaCNPJ: textoOuNulo(b.ReferenciaCNPJ), ReferenciaPGFN: textoOuNulo(b.ReferenciaPGFN),
		ReferenciaRegimes: textoOuNulo(b.ReferenciaRegimes), AtualizadaEm: b.AtualizadaEm,
	}
	total, err := s.dividaTotal(ctx, cat)
	if err != nil {
		return Estatisticas{}, traduzir(err)
	}
	r.DividaTotal = total

	var empresas, socios, devedores *int64
	anterior := func(fonte string, ref string, destino ...any) error {
		err := s.pool.QueryRow(ctx, `SELECT empresas_ativas, socios, empresas_com_divida FROM bases
WHERE esquema = $1 AND versao <> $2 AND atualizada_em < $3 AND `+fonte+` <> $4
ORDER BY atualizada_em DESC LIMIT 1`, s.esquema, b.Versao, b.AtualizadaEm, ref).Scan(destino...)
		if errors.Is(err, pgx.ErrNoRows) || semBase(err) {
			return nil // sem base anterior (ou sem a tabela de controle)
		}
		return err
	}
	var ignorar *int64
	if err := anterior("referencia_cnpj", b.ReferenciaCNPJ, &empresas, &socios, &ignorar); err != nil {
		return Estatisticas{}, traduzir(err)
	}
	if err := anterior("referencia_pgfn", b.ReferenciaPGFN, &ignorar, &ignorar, &devedores); err != nil {
		return Estatisticas{}, traduzir(err)
	}
	r.Variacao = Variacao{
		EmpresasAtivas:    variacao(b.Empresas, empresas),
		Socios:            variacao(b.Socios, socios),
		EmpresasComDivida: variacao(b.Devedores, devedores),
	}
	return r, nil
}

// dividaTotal é a soma da dívida da base em uso: da meta, ou somada uma vez
// por versão em esquema anterior à EstruturaFicha.
func (s *Servico) dividaTotal(ctx context.Context, cat *catalogo) (float64, error) {
	cat.muDivida.Lock()
	defer cat.muDivida.Unlock()
	if cat.dividaTotal == nil {
		var v float64
		if err := s.pool.QueryRow(ctx, s.sql(`SELECT coalesce(sum(total), 0)::float8 FROM {E}.divida`)).Scan(&v); err != nil {
			return 0, err
		}
		cat.dividaTotal = &v
	}
	return *cat.dividaTotal, nil
}

// variacao é a variação percentual (duas casas) de atual contra anterior;
// nil sem anterior ou com anterior zero.
func variacao(atual int64, anterior *int64) *float64 {
	if anterior == nil || *anterior == 0 {
		return nil
	}
	v := math.Round(float64(atual-*anterior)/float64(*anterior)*10000) / 100
	return &v
}

func textoOuNulo(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
