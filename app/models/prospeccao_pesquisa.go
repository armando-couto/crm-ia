package models

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// -----------------------------------------------------------------------------
// Pesquisas recentes da prospecção (migração 029): os últimos filtros de cada
// usuário, com o total encontrado e o instante, para o cartão "minha última
// pesquisa" e o atalho de refazer a busca. Só os 5 mais recentes ficam.
// -----------------------------------------------------------------------------

// MaxPesquisasRecentes é quantas pesquisas ficam guardadas por usuário.
const MaxPesquisasRecentes = 5

// Modos do total (os mesmos de ProspContagem.total_modo).
var prospTotalModos = []string{"", "exato", "teto", "limite_superior"}

// Onde a pesquisa terminou: na prévia (resultados) ou numa lista gerada.
const (
	PesquisaAcaoPrevia = "previa"
	PesquisaAcaoLista  = "lista"
)

// maxResumoPesquisa é o tamanho do texto curto da pesquisa.
const maxResumoPesquisa = 200

// ProspPesquisaRecente é uma pesquisa feita por um usuário. criada_em é o
// instante da última vez que a pesquisa foi feita (repetir renova).
type ProspPesquisaRecente struct {
	ID           int64        `json:"id"`
	Filtros      ProspFiltros `json:"filtros"`
	Ordem        string       `json:"ordem"`
	Resumo       string       `json:"resumo"` // texto curto: "Restaurantes · Fortaleza/CE"
	Total        *int         `json:"total"`
	TotalModo    string       `json:"total_modo"`
	Acao         string       `json:"acao"` // previa | lista
	PesquisadaEm time.Time    `json:"criada_em"`
}

// Validar normaliza e confere filtros, ordem e total (mensagens para a tela).
func (p *ProspPesquisaRecente) Validar() error {
	p.Filtros.Normalizar()
	if err := p.Filtros.Validar(); err != nil {
		return err
	}
	if !ProspOrdemValida(p.Ordem) {
		return fmt.Errorf("ordenação inválida")
	}
	if p.Ordem == "" {
		p.Ordem = OrdemRelevancia
	}
	if p.Total != nil && *p.Total < 0 {
		return fmt.Errorf("total inválido")
	}
	if !slices.Contains(prospTotalModos, p.TotalModo) {
		return fmt.Errorf("modo do total inválido: %s", p.TotalModo)
	}
	switch p.Acao {
	case "":
		p.Acao = PesquisaAcaoPrevia
	case PesquisaAcaoPrevia, PesquisaAcaoLista:
	default:
		return fmt.Errorf("ação inválida: %s (use previa ou lista)", p.Acao)
	}
	p.Resumo = cortarTexto(espacosSimples(p.Resumo), maxResumoPesquisa)
	return nil
}

// chave identifica o filtro: a mesma pesquisa repetida atualiza a linha.
func (p *ProspPesquisaRecente) chave() (string, []byte, error) {
	filtros, err := json.Marshal(p.Filtros)
	if err != nil {
		return "", nil, err
	}
	soma := sha256.Sum256(append(append([]byte{}, filtros...), "|"+p.Ordem...))
	return hex.EncodeToString(soma[:]), filtros, nil
}

// RegistrarProspPesquisaRecente grava (ou renova) a pesquisa do usuário e
// apaga as que passaram das MaxPesquisasRecentes mais novas. Preenche ID e
// PesquisadaEm.
func RegistrarProspPesquisaRecente(db Executor, userID int64, p *ProspPesquisaRecente) error {
	chave, filtros, err := p.chave()
	if err != nil {
		return err
	}
	if err := db.QueryRow(`
		INSERT INTO prospeccao_pesquisas_recentes (user_id, chave, filtros, ordem, total, total_modo, resumo, acao)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id, chave) DO UPDATE
		   SET total = EXCLUDED.total, total_modo = EXCLUDED.total_modo, resumo = EXCLUDED.resumo,
		       acao = EXCLUDED.acao, pesquisada_em = NOW()
		RETURNING id, pesquisada_em`,
		userID, chave, string(filtros), p.Ordem, p.Total, p.TotalModo, p.Resumo, p.Acao,
	).Scan(&p.ID, &p.PesquisadaEm); err != nil {
		return err
	}
	_, err = db.Exec(`
		DELETE FROM prospeccao_pesquisas_recentes
		WHERE user_id = $1 AND id NOT IN (
		    SELECT id FROM prospeccao_pesquisas_recentes WHERE user_id = $1
		    ORDER BY pesquisada_em DESC, id DESC LIMIT $2)`, userID, MaxPesquisasRecentes)
	return err
}

// ListProspPesquisasRecentes devolve as pesquisas do usuário, da mais nova
// para a mais antiga (no máximo MaxPesquisasRecentes).
func ListProspPesquisasRecentes(db Executor, userID int64) ([]ProspPesquisaRecente, error) {
	rows, err := db.Query(`
		SELECT id, filtros, ordem, total, total_modo, resumo, acao, pesquisada_em
		FROM prospeccao_pesquisas_recentes WHERE user_id = $1
		ORDER BY pesquisada_em DESC, id DESC LIMIT $2`, userID, MaxPesquisasRecentes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProspPesquisaRecente{}
	for rows.Next() {
		var p ProspPesquisaRecente
		var filtros []byte
		var total *int64
		if err := rows.Scan(&p.ID, &filtros, &p.Ordem, &total, &p.TotalModo, &p.Resumo, &p.Acao, &p.PesquisadaEm); err != nil {
			return nil, err
		}
		if total != nil {
			t := int(*total)
			p.Total = &t
		}
		_ = json.Unmarshal(filtros, &p.Filtros)
		out = append(out, p)
	}
	return out, rows.Err()
}
