package models

import (
	"database/sql"
	"encoding/json"
)

// -----------------------------------------------------------------------------
// Página da empresa na prospecção (GET /prospeccao/empresas/{cnpj}): o que o
// CRM já sabe do CNPJ (empresa, lead, listas em que aparece) e o último
// enriquecimento guardado num item de lista. A ficha em si vem da plataforma.
// -----------------------------------------------------------------------------

// ProspListaRef identifica uma lista de prospecção.
type ProspListaRef struct {
	ID   int64  `json:"id"`
	Nome string `json:"nome"`
}

// ProspVinculoCRM é o bloco "crm" da página da empresa.
type ProspVinculoCRM struct {
	CompanyID *int64          `json:"company_id"`
	LeadID    *int64          `json:"lead_id"`
	Listas    []ProspListaRef `json:"listas"`
}

// maxListasDaFicha limita as listas devolvidas na página da empresa.
const maxListasDaFicha = 20

// ProspVinculoCRMPorCNPJ devolve a empresa do CRM com o CNPJ (a mais antiga),
// o lead do CNPJ (aberto primeiro, depois o mais recente) e as listas em que
// ele aparece (mais recentes primeiro). CNPJ sem vínculo volta com nulos e
// lista vazia, nunca com erro.
func ProspVinculoCRMPorCNPJ(db Executor, cnpj string) (*ProspVinculoCRM, error) {
	cnpj = NormalizarCNPJ(cnpj)
	out := &ProspVinculoCRM{Listas: []ProspListaRef{}}
	empresas, err := CNPJsNoCRM(db, []string{cnpj})
	if err != nil {
		return nil, err
	}
	if id, ok := empresas[cnpj]; ok {
		out.CompanyID = &id
	}

	var lead int64
	err = db.QueryRow(`
		SELECT id FROM leads
		WHERE cnpj = $1 OR (company_id IS NOT NULL AND company_id = $2)
		ORDER BY (estado IN ('convertido', 'descartado')), atualizado_em DESC, id DESC
		LIMIT 1`, cnpj, out.CompanyID).Scan(&lead)
	switch {
	case err == nil:
		out.LeadID = &lead
	case err != sql.ErrNoRows:
		return nil, err
	}

	rows, err := db.Query(`
		SELECT l.id, l.nome FROM prospeccao_listas l
		WHERE EXISTS (SELECT 1 FROM prospeccao_itens i WHERE i.lista_id = l.id AND i.cnpj = $1)
		ORDER BY l.criado_em DESC, l.id DESC
		LIMIT $2`, cnpj, maxListasDaFicha)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r ProspListaRef
		if err := rows.Scan(&r.ID, &r.Nome); err != nil {
			return nil, err
		}
		out.Listas = append(out.Listas, r)
	}
	return out, rows.Err()
}

// UltimoEnriquecimentoPorCNPJ devolve o enriquecimento mais recente gravado
// para o CNPJ em qualquer lista (perfil já com CPF mascarado; o bruto do
// provedor nunca é lido). Sem enriquecimento: nil, sem erro.
func UltimoEnriquecimentoPorCNPJ(db Executor, cnpj string) (*PerfilContato, error) {
	var bruto []byte
	err := db.QueryRow(`
		SELECT enriquecimento FROM prospeccao_itens
		WHERE cnpj = $1 AND enriquecimento IS NOT NULL AND enriquecimento <> 'null'::jsonb
		ORDER BY enriquecido_em DESC NULLS LAST, id DESC
		LIMIT 1`, NormalizarCNPJ(cnpj)).Scan(&bruto)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p PerfilContato
	if err := json.Unmarshal(bruto, &p); err != nil {
		return nil, nil // perfil ilegível não derruba a página
	}
	return &p, nil
}
