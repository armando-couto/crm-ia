package models

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// -----------------------------------------------------------------------------
// Prospecção: tipos do contrato (docs/PROSPECCAO.md e docs/PROSPECCAO-ADENDO.md).
// Os nomes JSON valem exatamente como escritos lá. Os tipos que vêm da base
// pública da plataforma levam o prefixo Prosp para não colidir com o resto do
// pacote (Company, Contact, ContactList…).
// -----------------------------------------------------------------------------

// Executor é o que *sql.DB e *sql.Tx têm em comum. As funções de escrita da
// prospecção o recebem para poderem participar da transação de quem chama.
type Executor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// Portes da Receita (01, 03, 05, 00).
const (
	PorteME           = "me"
	PorteEPP          = "epp"
	PorteDemais       = "demais"
	PorteNaoInformado = "nao_informado"
)

// Ordens da busca. "base" só aparece em respostas (ordem_aplicada), quando o
// conjunto é grande demais para ordenar. "relevancia" aparece na tela como
// "Melhores contatos".
const (
	OrdemRelevancia  = "relevancia"
	OrdemRecentes    = "recentes"
	OrdemAntigas     = "antigas"
	OrdemCapitalDesc = "capital_desc"
	OrdemCapitalAsc  = "capital_asc"
	OrdemDividaDesc  = "divida_desc"
	OrdemMunicipio   = "municipio" // nome do município, depois razão social
	OrdemRazao       = "razao"     // razão social de A a Z
	OrdemAleatoria   = "aleatoria"
	OrdemBase        = "base"
)

// ProspOrdens são as ordens que o usuário pode pedir.
var ProspOrdens = []string{OrdemRelevancia, OrdemRecentes, OrdemAntigas, OrdemCapitalDesc, OrdemCapitalAsc,
	OrdemDividaDesc, OrdemMunicipio, OrdemRazao, OrdemAleatoria}

// Regimes tributários (filtros.regimes e Empresa.regime). Os três primeiros
// vêm do arquivo do Simples; os quatro últimos, do conjunto "Regimes
// Tributários" da Receita (ano mais recente declarado pela raiz do CNPJ).
const (
	RegimeSimples         = "simples"          // optante do Simples hoje
	RegimeExcluidoSimples = "excluido_simples" // já foi optante e foi excluído
	RegimeForaSimples     = "fora_simples"     // nunca optou
	RegimeLucroReal       = "lucro_real"
	RegimeLucroPresumido  = "lucro_presumido"
	RegimeLucroArbitrado  = "lucro_arbitrado"
	RegimeImuneIsenta     = "imune_isenta"
)

// ProspRegimes é a lista fechada de regimes, na ordem da tela.
var ProspRegimes = []string{RegimeSimples, RegimeExcluidoSimples, RegimeForaSimples,
	RegimeLucroReal, RegimeLucroPresumido, RegimeLucroArbitrado, RegimeImuneIsenta}

// ProspRegimeValido diz se r é um dos regimes do contrato.
func ProspRegimeValido(r string) bool { return slices.Contains(ProspRegimes, r) }

// ProspRegimeRotulo é o nome do regime para pessoas (tela, CSV).
func ProspRegimeRotulo(r string) string {
	switch r {
	case RegimeSimples:
		return "Simples Nacional"
	case RegimeExcluidoSimples:
		return "Excluído do Simples"
	case RegimeForaSimples:
		return "Fora do Simples"
	case RegimeLucroReal:
		return "Lucro real"
	case RegimeLucroPresumido:
		return "Lucro presumido"
	case RegimeLucroArbitrado:
		return "Lucro arbitrado"
	case RegimeImuneIsenta:
		return "Imune ou isenta"
	}
	return r
}

// Tipos de e-mail do filtro email_tipo: pessoal = domínio de webmail
// gratuito (gmail, hotmail, outlook…); corporativo = qualquer outro.
const (
	EmailTipoCorporativo = "corporativo"
	EmailTipoPessoal     = "pessoal"
)

// Limites dos filtros novos.
const (
	RaioMinimoKm        = 1
	RaioMaximoKm        = 300
	MinLetrasSocioNome  = 3   // socio_nome e logradouro (sem contar espaços)
	MaxLetrasTextoBusca = 150 // logradouro e socio_nome
	MaxLetrasNumero     = 20
)

// CNAEPrefixoValido aceita a letra de uma seção do CNAE (A a U, maiúscula:
// "G" = comércio) ou um prefixo numérico de 2 a 5 dígitos ("45", "4711").
func CNAEPrefixoValido(p string) bool {
	if len(p) == 1 {
		return p[0] >= 'A' && p[0] <= 'U'
	}
	return len(p) >= 2 && len(p) <= 5 && strings.Trim(p, "0123456789") == ""
}

// ProspOrdemValida aceita vazio (vale relevância).
func ProspOrdemValida(o string) bool { return o == "" || slices.Contains(ProspOrdens, o) }

// ProspFiltros é o filtro da busca na base pública (interface Filtros).
type ProspFiltros struct {
	UFs                 []string `json:"ufs,omitempty"`
	Municipios          []int    `json:"municipios,omitempty"`
	CNAEs               []int    `json:"cnaes,omitempty"`
	CNAEPrefixos        []string `json:"cnae_prefixos,omitempty"`
	CNAESecundario      bool     `json:"cnae_secundario,omitempty"`
	Portes              []string `json:"portes,omitempty"`
	Naturezas           []int    `json:"naturezas,omitempty"`
	Matriz              string   `json:"matriz,omitempty"`  // todas | matriz | filial
	Simples             string   `json:"simples,omitempty"` // todos | sim | nao
	MEI                 string   `json:"mei,omitempty"`     // todos | sim | nao
	IncluirPF           bool     `json:"incluir_pf,omitempty"`
	AberturaDe          string   `json:"abertura_de,omitempty"`
	AberturaAte         string   `json:"abertura_ate,omitempty"`
	AberturaUltimosDias int      `json:"abertura_ultimos_dias,omitempty"`
	CapitalMin          *float64 `json:"capital_min,omitempty"`
	CapitalMax          *float64 `json:"capital_max,omitempty"`
	ComTelefone         bool     `json:"com_telefone,omitempty"`
	ComCelular          bool     `json:"com_celular,omitempty"`
	ComEmail            bool     `json:"com_email,omitempty"`
	OcultarContador     bool     `json:"ocultar_contador,omitempty"`
	Divida              string   `json:"divida,omitempty"` // todos | com | sem
	DividaMin           *float64 `json:"divida_min,omitempty"`
	DividaMax           *float64 `json:"divida_max,omitempty"`
	Bairros             []string `json:"bairros,omitempty"`
	CEPs                []string `json:"ceps,omitempty"`
	Nome                string   `json:"nome,omitempty"`
	CNPJs               []string `json:"cnpjs,omitempty"`
	// Regimes: OU entre os valores de ProspRegimes.
	Regimes []string `json:"regimes,omitempty"`
	// Logradouro: trecho do endereço (tipo + logradouro), sem acento e sem
	// caixa. Numero: igual ao número, só junto com o logradouro.
	Logradouro string `json:"logradouro,omitempty"`
	Numero     string `json:"numero,omitempty"`
	// Raio: empresas cujo centro do município fica a até RaioKm do centro do
	// município RaioMunicipio (código da Receita). Os dois andam juntos.
	RaioKm        *float64 `json:"raio_km,omitempty"`
	RaioMunicipio int      `json:"raio_municipio,omitempty"`
	// Habitantes do município (IBGE, estimativa ou censo mais recente).
	HabitantesMin *int `json:"habitantes_min,omitempty"`
	HabitantesMax *int `json:"habitantes_max,omitempty"`
	// ComFixo: ao menos um telefone fixo.
	ComFixo bool `json:"com_fixo,omitempty"`
	// EmailTipo: corporativo | pessoal (vazio não filtra).
	EmailTipo string `json:"email_tipo,omitempty"`
	// SocioNome: trecho do nome de um sócio (dado público; o app audita quem
	// busca por ele).
	SocioNome string `json:"socio_nome,omitempty"`
}

// MaxCNPJsFiltro é o teto de filtros.cnpjs (lista colada ou vinda de arquivo).
const MaxCNPJsFiltro = 5000

// TemObrigatorio diz se há ao menos um entre ufs, municipios, cnaes,
// cnae_prefixos, cnpjs e o raio (cidade do centro): sem isso a plataforma
// responde 422.
func (f ProspFiltros) TemObrigatorio() bool {
	return len(f.UFs) > 0 || len(f.Municipios) > 0 || len(f.CNAEs) > 0 || len(f.CNAEPrefixos) > 0 || len(f.CNPJs) > 0 || f.temRaio()
}

// temRaio diz se o raio veio completo (distância e cidade do centro).
func (f ProspFiltros) temRaio() bool { return f.RaioKm != nil && f.RaioMunicipio > 0 }

// letrasSemEspaco conta os caracteres que não são espaço (a regra das 3
// letras da plataforma).
func letrasSemEspaco(s string) int { return utf8.RuneCountInString(strings.ReplaceAll(s, " ", "")) }

// UsaSocioNome diz se a busca procura empresas pelo nome de um sócio (o que
// vai para a trilha de auditoria). Com cnpjs o filtro é ignorado.
func (f ProspFiltros) UsaSocioNome() bool { return f.SocioNome != "" && len(f.CNPJs) == 0 }

// espacosSimples apara e troca qualquer sequência de espaços por um só.
func espacosSimples(s string) string { return strings.Join(strings.Fields(s), " ") }

// Normalizar apara textos, põe UFs em maiúsculas e deixa os CNPJs na forma
// normalizada, sem repetidos (a ordem de entrada é mantida).
func (f *ProspFiltros) Normalizar() {
	for i, uf := range f.UFs {
		f.UFs[i] = strings.ToUpper(strings.TrimSpace(uf))
	}
	for i, p := range f.CNAEPrefixos {
		f.CNAEPrefixos[i] = strings.ToUpper(strings.TrimSpace(p))
	}
	f.Nome = strings.TrimSpace(f.Nome)
	f.Logradouro = espacosSimples(f.Logradouro)
	f.Numero = strings.TrimSpace(f.Numero)
	f.SocioNome = espacosSimples(f.SocioNome)
	f.EmailTipo = strings.ToLower(strings.TrimSpace(f.EmailTipo))
	if len(f.Regimes) > 0 {
		limpos := make([]string, 0, len(f.Regimes))
		for _, r := range f.Regimes {
			r = strings.ToLower(strings.TrimSpace(r))
			if r != "" && !slices.Contains(limpos, r) {
				limpos = append(limpos, r)
			}
		}
		f.Regimes = limpos
	}
	if len(f.CNPJs) > 0 {
		visto := make(map[string]bool, len(f.CNPJs))
		limpos := make([]string, 0, len(f.CNPJs))
		for _, c := range f.CNPJs {
			c = NormalizarCNPJ(c)
			if c == "" || visto[c] {
				continue
			}
			visto[c] = true
			limpos = append(limpos, c)
		}
		f.CNPJs = limpos
	}
}

// Validar aplica as regras que o app pode conferir sem a plataforma. A
// mensagem é a que vai para a tela (422, codigo "filtro_invalido").
func (f ProspFiltros) Validar() error {
	if !f.TemObrigatorio() {
		return fmt.Errorf("escolha um segmento (CNAE) ou um lugar (UF ou cidade)")
	}
	if len(f.CNPJs) > MaxCNPJsFiltro {
		return fmt.Errorf("a lista de CNPJs aceita até %d por vez", MaxCNPJsFiltro)
	}
	for _, c := range f.CNPJs {
		if !CNPJValido(c) {
			return fmt.Errorf("CNPJ inválido na lista: %s", c)
		}
	}
	if len(f.CNPJs) > 0 {
		return nil // com cnpjs os demais filtros são ignorados (exceto incluir_pf)
	}
	if f.MEI == "sim" && !f.IncluirPF {
		return fmt.Errorf("para filtrar MEI, ligue 'incluir MEI e empresário individual'")
	}
	if f.Nome != "" && utf8.RuneCountInString(f.Nome) < 3 {
		return fmt.Errorf("a busca por nome precisa de pelo menos 3 letras")
	}
	// Conferidos na ficha pela plataforma: exigem cidade, raio ou CNAE (422 lá).
	if (f.Nome != "" || f.Logradouro != "" || f.SocioNome != "" || len(f.Bairros) > 0 || len(f.CEPs) > 0) &&
		len(f.Municipios) == 0 && len(f.CNAEs) == 0 && len(f.CNAEPrefixos) == 0 && !f.temRaio() {
		return fmt.Errorf("para filtrar por nome, sócio, rua, bairro ou CEP, escolha também uma cidade, um raio ou um CNAE")
	}
	for _, p := range f.CNAEPrefixos {
		if !CNAEPrefixoValido(p) {
			return fmt.Errorf("prefixo de CNAE inválido: %s (use a seção, de A a U, ou de 2 a 5 dígitos)", p)
		}
	}
	for _, uf := range f.UFs {
		if len(uf) != 2 {
			return fmt.Errorf("UF inválida: %s", uf)
		}
	}
	return f.validarNovos()
}

// validarNovos confere os filtros da pesquisa por filtros ampliada (regime,
// endereço, raio, habitantes, tipo de e-mail, sócio) e as faixas numéricas.
func (f ProspFiltros) validarNovos() error {
	for _, r := range f.Regimes {
		if !ProspRegimeValido(r) {
			return fmt.Errorf("regime tributário inválido: %s", r)
		}
	}
	if f.Numero != "" && f.Logradouro == "" {
		return fmt.Errorf("para filtrar pelo número, informe também o logradouro")
	}
	if f.Logradouro != "" && letrasSemEspaco(f.Logradouro) < MinLetrasSocioNome {
		return fmt.Errorf("a busca por rua precisa de pelo menos %d letras", MinLetrasSocioNome)
	}
	if utf8.RuneCountInString(f.Logradouro) > MaxLetrasTextoBusca {
		return fmt.Errorf("o logradouro aceita até %d letras", MaxLetrasTextoBusca)
	}
	if utf8.RuneCountInString(f.Numero) > MaxLetrasNumero {
		return fmt.Errorf("o número aceita até %d caracteres", MaxLetrasNumero)
	}
	if (f.RaioKm != nil) != (f.RaioMunicipio != 0) {
		return fmt.Errorf("para buscar por raio, informe a cidade do centro e a distância em km")
	}
	if f.RaioKm != nil {
		if r := *f.RaioKm; math.IsNaN(r) || r < RaioMinimoKm || r > RaioMaximoKm {
			return fmt.Errorf("o raio deve ficar entre %d e %d km", RaioMinimoKm, RaioMaximoKm)
		}
		if f.RaioMunicipio < 0 {
			return fmt.Errorf("cidade do centro do raio inválida: %d", f.RaioMunicipio)
		}
	}
	if (f.HabitantesMin != nil && *f.HabitantesMin < 0) || (f.HabitantesMax != nil && *f.HabitantesMax < 0) {
		return fmt.Errorf("o número de habitantes não pode ser negativo")
	}
	if f.HabitantesMin != nil && f.HabitantesMax != nil && *f.HabitantesMin > *f.HabitantesMax {
		return fmt.Errorf("habitantes: o mínimo não pode passar do máximo")
	}
	if f.CapitalMin != nil && f.CapitalMax != nil && *f.CapitalMin > *f.CapitalMax {
		return fmt.Errorf("capital social: o mínimo não pode passar do máximo")
	}
	if f.DividaMin != nil && f.DividaMax != nil && *f.DividaMin > *f.DividaMax {
		return fmt.Errorf("dívida ativa: o mínimo não pode passar do máximo")
	}
	switch f.EmailTipo {
	case "", EmailTipoCorporativo, EmailTipoPessoal:
	default:
		return fmt.Errorf("tipo de e-mail inválido: %s (use corporativo ou pessoal)", f.EmailTipo)
	}
	if f.SocioNome != "" {
		n := utf8.RuneCountInString(f.SocioNome)
		if letrasSemEspaco(f.SocioNome) < MinLetrasSocioNome {
			return fmt.Errorf("a busca por sócio precisa de pelo menos %d letras", MinLetrasSocioNome)
		}
		if n > MaxLetrasTextoBusca {
			return fmt.Errorf("o nome do sócio aceita até %d letras", MaxLetrasTextoBusca)
		}
	}
	return nil
}

// ProspTelefone é um telefone da empresa, de um sócio ou de um decisor.
// numero: só dígitos com DDD (celular = 11; fixo e indefinido = 10).
type ProspTelefone struct {
	Numero        string `json:"numero"`
	Tipo          string `json:"tipo"` // celular | fixo | indefinido
	Compartilhado bool   `json:"compartilhado,omitempty"`
	WhatsApp      *bool  `json:"whatsapp,omitempty"`
	NaoPerturbe   *bool  `json:"nao_perturbe,omitempty"`
	Origem        string `json:"origem,omitempty"` // receita | wholead | manual
	Pessoa        string `json:"pessoa,omitempty"`
	Principal     bool   `json:"principal,omitempty"`
	Invalido      bool   `json:"invalido,omitempty"`
}

// Tipos e origens de telefone.
const (
	TelefoneCelular    = "celular"
	TelefoneFixo       = "fixo"
	TelefoneIndefinido = "indefinido"

	OrigemContatoReceita = "receita"
	OrigemContatoWhoLead = "wholead"
	OrigemContatoManual  = "manual"
)

// ProspSocio é o sócio como vem da Receita (documento já mascarado).
type ProspSocio struct {
	Nome          string  `json:"nome"`
	Qualificacao  string  `json:"qualificacao"`
	Desde         *string `json:"desde"`
	Tipo          string  `json:"tipo"` // pf | pj | estrangeiro
	Documento     string  `json:"documento"`
	Representante string  `json:"representante,omitempty"`
	// FaixaEtaria: faixa de idade informada pela Receita, já como texto
	// ("41 a 50 anos"); nula quando a Receita não informa.
	FaixaEtaria *string `json:"faixa_etaria"`
}

// ProspDivida é o resumo da dívida ativa (PGFN) do CNPJ.
type ProspDivida struct {
	Total      float64  `json:"total"`
	Inscricoes int      `json:"inscricoes"`
	EmCobranca float64  `json:"em_cobranca"`
	Regular    float64  `json:"regular"`
	Tipos      []string `json:"tipos"`
	Ajuizada   bool     `json:"ajuizada"`
	MaisAntiga *string  `json:"mais_antiga"`
	Referencia string   `json:"referencia"`
}

// ProspCodigoDescricao serve a natureza jurídica e aos CNAEs.
type ProspCodigoDescricao struct {
	Codigo    int    `json:"codigo"`
	Descricao string `json:"descricao"`
}

// ProspEndereco é o endereço do estabelecimento.
type ProspEndereco struct {
	TipoLogradouro  string `json:"tipo_logradouro"`
	Logradouro      string `json:"logradouro"`
	Numero          string `json:"numero"`
	Complemento     string `json:"complemento"`
	Bairro          string `json:"bairro"`
	CEP             string `json:"cep"`
	Municipio       string `json:"municipio"`
	MunicipioCodigo int    `json:"municipio_codigo"`
	UF              string `json:"uf"`
}

// ProspEmpresa é a ficha inteira de um CNPJ na base pública (interface Empresa).
type ProspEmpresa struct {
	CNPJ             string                 `json:"cnpj"`
	Matriz           bool                   `json:"matriz"`
	RazaoSocial      string                 `json:"razao_social"`
	NomeFantasia     string                 `json:"nome_fantasia"`
	Natureza         ProspCodigoDescricao   `json:"natureza"`
	PessoaFisica     bool                   `json:"pessoa_fisica"`
	Porte            string                 `json:"porte"`
	Capital          *float64               `json:"capital"`
	Abertura         *string                `json:"abertura"`
	Situacao         string                 `json:"situacao"`
	SituacaoDesde    *string                `json:"situacao_desde"`
	Simples          bool                   `json:"simples"`
	MEI              bool                   `json:"mei"`
	CNAE             ProspCodigoDescricao   `json:"cnae"`
	CNAEsSecundarios []ProspCodigoDescricao `json:"cnaes_secundarios"`
	Endereco         ProspEndereco          `json:"endereco"`
	Telefones        []ProspTelefone        `json:"telefones"`
	Email            string                 `json:"email"`
	EmailTipo        string                 `json:"email_tipo"` // corporativo | gratuito | contabilidade | ""
	Socios           []ProspSocio           `json:"socios"`
	Divida           *ProspDivida           `json:"divida"`
	Qualidade        int                    `json:"qualidade"`
	Referencia       string                 `json:"referencia"`
	// Regime: um de ProspRegimes ou nulo (ficha gravada antes do campo, ou
	// base sem a informação).
	Regime *string `json:"regime"`
	// Datas de entrada e saída do Simples e do MEI (arquivo do Simples).
	SimplesOpcao    *string `json:"simples_opcao"`
	SimplesExclusao *string `json:"simples_exclusao"`
	MEIOpcao        *string `json:"mei_opcao"`
	MEIExclusao     *string `json:"mei_exclusao"`
	// RegimesHistorico: todos os anos declarados pela raiz nos "Regimes
	// Tributários" da Receita, do mais antigo ao mais recente.
	RegimesHistorico []ProspRegimeAno `json:"regimes_historico"`
	// DividasHistorico: dívida ativa por trimestre da PGFN carregado.
	DividasHistorico []ProspDividaTrimestre `json:"dividas_historico"`
	// Filiais: estabelecimentos ativos da mesma raiz (no máximo 50; a matriz
	// também aparece, marcada). FiliaisTotal é o total da raiz.
	Filiais      []ProspFilial `json:"filiais"`
	FiliaisTotal int           `json:"filiais_total"`
}

// ProspRegimeAno é o regime declarado pela raiz do CNPJ num ano.
type ProspRegimeAno struct {
	Ano    int    `json:"ano"`
	Regime string `json:"regime"`
}

// ProspDividaTrimestre é o retrato da dívida ativa num trimestre da PGFN.
type ProspDividaTrimestre struct {
	Referencia string  `json:"referencia"` // "2026-T3"
	Total      float64 `json:"total"`
	Inscricoes int     `json:"inscricoes"`
}

// ProspFilial é um estabelecimento ativo da mesma raiz (grupo da empresa).
type ProspFilial struct {
	CNPJ         string   `json:"cnpj"`
	NomeFantasia *string  `json:"nome_fantasia"`
	Abertura     *string  `json:"abertura"`
	Municipio    string   `json:"municipio"`
	UF           string   `json:"uf"`
	Matriz       bool     `json:"matriz"`
	Situacao     string   `json:"situacao"` // "ativa": a base só tem ativas
	DividaTotal  *float64 `json:"divida_total"`
}

// CompletarColecoes troca coleções nulas por vazias, para a ficha sair com
// listas ([]) mesmo quando veio de uma versão da base sem os campos.
func (e *ProspEmpresa) CompletarColecoes() {
	if e.CNAEsSecundarios == nil {
		e.CNAEsSecundarios = []ProspCodigoDescricao{}
	}
	if e.Telefones == nil {
		e.Telefones = []ProspTelefone{}
	}
	if e.Socios == nil {
		e.Socios = []ProspSocio{}
	}
	if e.RegimesHistorico == nil {
		e.RegimesHistorico = []ProspRegimeAno{}
	}
	if e.DividasHistorico == nil {
		e.DividasHistorico = []ProspDividaTrimestre{}
	}
	if e.Filiais == nil {
		e.Filiais = []ProspFilial{}
	}
}

// ProspEmpresaPrevia é a linha da prévia gratuita: sem contato e sem sócios.
type ProspEmpresaPrevia struct {
	CNPJ         string               `json:"cnpj"`
	RazaoSocial  string               `json:"razao_social"`
	NomeFantasia string               `json:"nome_fantasia"`
	CNAE         ProspCodigoDescricao `json:"cnae"`
	Porte        string               `json:"porte"`
	Abertura     *string              `json:"abertura"`
	Capital      *float64             `json:"capital"`
	Municipio    string               `json:"municipio"`
	UF           string               `json:"uf"`
	PessoaFisica bool                 `json:"pessoa_fisica"`
	MEI          bool                 `json:"mei"`
	TemCelular   bool                 `json:"tem_celular"`
	TemTelefone  bool                 `json:"tem_telefone"`
	TemEmail     bool                 `json:"tem_email"`
	TemDivida    bool                 `json:"tem_divida"`
	SociosQtd    int                  `json:"socios_qtd"`
	Qualidade    int                  `json:"qualidade"`
	Regime       *string              `json:"regime"`
}

// ProspMunicipio é um item do catálogo de municípios. habitantes, lat e lon
// (centro do município) podem vir nulos quando a base não os tem.
type ProspMunicipio struct {
	Codigo     int      `json:"codigo"`
	Nome       string   `json:"nome"`
	UF         string   `json:"uf"`
	Empresas   int      `json:"empresas"`
	Habitantes *int     `json:"habitantes"`
	Lat        *float64 `json:"lat"`
	Lon        *float64 `json:"lon"`
}

// ProspMunicipioProximo é o município cujo centro fica mais perto de um ponto
// (GET /prospeccao/municipios/proximo, botão "usar meu local").
type ProspMunicipioProximo struct {
	Codigo      int     `json:"codigo"`
	Nome        string  `json:"nome"`
	UF          string  `json:"uf"`
	DistanciaKm float64 `json:"distancia_km"`
}

// CoordenadaValida confere latitude (-90 a 90) e longitude (-180 a 180).
func CoordenadaValida(lat, lon float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lon) && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// ProspContagem é o total da busca. total_modo: "exato" ou "teto" (a contagem
// parou em 10.001: total = 10000 e a tela mostra "mais de 10.000"); as
// parciais vêm nulas em "teto".
type ProspContagem struct {
	Total               int                   `json:"total"`
	TotalModo           string                `json:"total_modo"`
	TotalLimiteSuperior *int                  `json:"total_limite_superior,omitempty"`
	Parciais            ProspContagemParciais `json:"parciais"`
}

type ProspContagemParciais struct {
	ComCelular          *int `json:"com_celular"`
	ComEmail            *int `json:"com_email"`
	ComDivida           *int `json:"com_divida"`
	ComFixo             *int `json:"com_fixo"`
	ComEmailCorporativo *int `json:"com_email_corporativo"`
	ComEmailPessoal     *int `json:"com_email_pessoal"`
}

// ProspEstatisticas são os números da base pública para a tela inicial da
// prospecção (GET /prospeccao/estatisticas). Variacao: percentual contra a
// versão anterior da base; nulo quando não se sabe.
type ProspEstatisticas struct {
	EmpresasAtivas    int64                     `json:"empresas_ativas"`
	Socios            int64                     `json:"socios"`
	EmpresasComDivida int64                     `json:"empresas_com_divida"`
	DividaTotal       float64                   `json:"divida_total"`
	ReferenciaCNPJ    *string                   `json:"referencia_cnpj"`
	ReferenciaPGFN    *string                   `json:"referencia_pgfn"`
	ReferenciaRegimes *string                   `json:"referencia_regimes"`
	AtualizadaEm      *string                   `json:"atualizada_em"`
	Variacao          ProspEstatisticasVariacao `json:"variacao"`
}

type ProspEstatisticasVariacao struct {
	EmpresasAtivas    *float64 `json:"empresas_ativas"`
	Socios            *float64 `json:"socios"`
	EmpresasComDivida *float64 `json:"empresas_com_divida"`
}

// ProspCota é a cota mensal de leads do plano.
type ProspCota struct {
	Mes      string `json:"mes"`
	Limite   int    `json:"limite"`
	Usado    int    `json:"usado"`
	Restante int    `json:"restante"`
}

// ProspResumoPlataforma é o que GET /prospeccao devolve.
type ProspResumoPlataforma struct {
	Habilitada bool            `json:"habilitada"`
	Motivo     string          `json:"motivo"`
	Cota       ProspCota       `json:"cota"`
	Base       ProspBaseResumo `json:"base"`
}

type ProspBaseResumo struct {
	Pronta         bool           `json:"pronta"`
	Amostra        bool           `json:"amostra"`
	ReferenciaCNPJ string         `json:"referencia_cnpj"`
	ReferenciaPGFN string         `json:"referencia_pgfn"`
	Versao         string         `json:"versao"`
	Empresas       int            `json:"empresas"`
	Carga          ProspBaseCarga `json:"carga"`
}

type ProspBaseCarga struct {
	Estado     string  `json:"estado"`
	Percentual float64 `json:"percentual"`
	Etapa      string  `json:"etapa"`
	Erro       string  `json:"erro"`
}

// PerfilContato é o resultado do enriquecimento de um item (Who Lead), já com
// o CPF das pessoas mascarado.
type PerfilContato struct {
	Provedor          string          `json:"provedor"`
	Demo              bool            `json:"demo"`
	ConsultadoEm      string          `json:"consultado_em"`
	Telefones         []ProspTelefone `json:"telefones"`
	Emails            []EmailContato  `json:"emails"`
	Pessoas           []PessoaContato `json:"pessoas"`
	FuncionariosFaixa string          `json:"funcionarios_faixa"`
	FaturamentoFaixa  string          `json:"faturamento_faixa"`
	Site              string          `json:"site"`
	Observacao        string          `json:"observacao"`
}

type EmailContato struct {
	Email    string `json:"email"`
	Tipo     string `json:"tipo,omitempty"`
	Validado *bool  `json:"validado,omitempty"`
	Pessoa   string `json:"pessoa,omitempty"`
}

// PessoaContato é um sócio, representante ou funcionário com seus contatos.
type PessoaContato struct {
	Nome      string          `json:"nome"`
	Documento string          `json:"documento"` // mascarado: ***123456**
	Papel     string          `json:"papel"`     // socio | representante | funcionario
	Cargo     string          `json:"cargo"`
	Telefones []ProspTelefone `json:"telefones"`
	Emails    []string        `json:"emails"`
}

// MascararCPF devolve ***123456** para um CPF de 11 dígitos; qualquer outra
// entrada volta só com asteriscos no lugar dos dígitos das pontas.
func MascararCPF(s string) string {
	d := SomenteDigitos(s)
	if len(d) != 11 {
		if d == "" {
			return ""
		}
		return strings.Repeat("*", len(d))
	}
	return "***" + d[3:9] + "**"
}

// NotaMotivo explica uma parcela da nota do item.
type NotaMotivo struct {
	Pontos int    `json:"pontos"`
	Texto  string `json:"texto"`
}

// NovoPedidoID gera o UUID (v4) que identifica a lista nas extrações da
// plataforma e a chave de idempotência dos resultados.
func NovoPedidoID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand não falha em sistemas suportados
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// cortarTexto limita s a n caracteres (não bytes), para caber na coluna.
func cortarTexto(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n]))
}

// jsonOu serializa v; em erro (ou nil) devolve o padrão informado.
func jsonOu(v any, padrao string) string {
	if v == nil {
		return padrao
	}
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return padrao
	}
	return string(b)
}

// likeContem monta o padrão de ILIKE "contém", escapando % e _.
func likeContem(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(s))
	return "%" + s + "%"
}
