// Package config lê o ambiente do serviço de dados públicos.
package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Endereços conferidos em 21 e 22/11/2026. O token do compartilhamento da
// Receita pode mudar, por isso é configuração.
const (
	CNPJURLPadrao = "https://arquivos.receitafederal.gov.br/public.php/dav/files/YggdBLfdninEJX9/"
	PGFNURLPadrao = "https://dadosabertos.pgfn.gov.br/"
	// RegimesURLPadrao é o compartilhamento "Regimes Tributários" da Receita
	// (conferido em 08/12/2026), recurso do mesmo conjunto do CNPJ.
	RegimesURLPadrao = "https://arquivos.receitafederal.gov.br/public.php/dav/files/MPPfFit7g7zdA8C/"
	// CatalogoCNPJPadrao é o conjunto "Cadastro Nacional da Pessoa Jurídica -
	// CNPJ" no Portal de Dados Abertos (dados.gov.br). O recurso "Inscrições
	// no CNPJ" dele aponta para a pasta da Receita.
	CatalogoCNPJPadrao = "https://dados.gov.br/dados/api/publico/conjuntos-dados/cadastro-nacional-da-pessoa-juridica---cnpj"
)

// Config é tudo que o serviço precisa para carregar e servir a base.
type Config struct {
	Ambiente    string
	Porta       string
	DatabaseURL string
	Token       string

	CNPJURL string
	// CNPJURLFixa diz que DADOS_CNPJ_URL foi definida: o catálogo do
	// dados.gov.br não é consultado.
	CNPJURLFixa bool
	// CatalogoCNPJ e ChaveDadosGovBR localizam a pasta da Receita pelo
	// dados.gov.br a cada ciclo (a API do portal exige a chave gratuita).
	CatalogoCNPJ    string
	ChaveDadosGovBR string
	PGFNURL         string
	// RegimesURL é a pasta WebDAV dos regimes tributários; vazia desliga a
	// fonte (DADOS_REGIMES_URL=desligado). RegimesURLFixa diz que
	// DADOS_REGIMES_URL foi definida: o catálogo do dados.gov.br não é
	// consultado.
	RegimesURL     string
	RegimesURLFixa bool
	// DirTrabalho guarda os zips baixados até a troca de base.
	DirTrabalho string
	// CargaAutomatica confere as fontes na subida e a cada IntervaloCarga.
	CargaAutomatica bool
	IntervaloCarga  time.Duration
	// Amostra serve a base fictícia embutida e nunca acessa a rede.
	Amostra bool
	// UFs recorta a carga (vazio = Brasil).
	UFs []string
	// Conexoes é o número de downloads simultâneos (o firewall da Receita
	// rejeita rajadas).
	Conexoes int
	// EspacoEntreRequisicoes é o intervalo mínimo entre requisições novas à
	// mesma fonte.
	EspacoEntreRequisicoes time.Duration
	// DiscoBancoGB é o espaço livre que o operador declara existir no disco
	// do PostgreSQL (o serviço não enxerga o disco do host).
	DiscoBancoGB int
	// TempoBusca é o statement_timeout das consultas de busca.
	TempoBusca time.Duration
	// EsperaPublicacao é o intervalo mínimo entre as duas listagens iguais
	// que tornam uma referência do CNPJ elegível.
	EsperaPublicacao time.Duration
}

func (c Config) EmDesenvolvimento() bool { return c.Ambiente == "development" }

var reUF = regexp.MustCompile(`^[A-Z]{2}$`)

// Carregar lê o ambiente e valida o essencial.
func Carregar() (Config, error) {
	c := Config{
		Ambiente:               texto("APP_ENV", "production"),
		Porta:                  texto("PORT", "7896"),
		DatabaseURL:            texto("DATABASE_URL", ""),
		Token:                  texto("DADOS_TOKEN", ""),
		CNPJURL:                comBarra(texto("DADOS_CNPJ_URL", CNPJURLPadrao)),
		CNPJURLFixa:            strings.TrimSpace(os.Getenv("DADOS_CNPJ_URL")) != "",
		CatalogoCNPJ:           texto("DADOS_CATALOGO_CNPJ", CatalogoCNPJPadrao),
		ChaveDadosGovBR:        texto("DADOS_GOVBR_CHAVE", ""),
		PGFNURL:                comBarra(texto("DADOS_PGFN_URL", PGFNURLPadrao)),
		RegimesURL:             enderecoRegimes(texto("DADOS_REGIMES_URL", RegimesURLPadrao)),
		RegimesURLFixa:         strings.TrimSpace(os.Getenv("DADOS_REGIMES_URL")) != "",
		DirTrabalho:            texto("DADOS_DIR_TRABALHO", "/trabalho"),
		CargaAutomatica:        booleano("DADOS_CARGA_AUTOMATICA", true),
		IntervaloCarga:         duracao("DADOS_CARGA_INTERVALO", 6*time.Hour),
		Amostra:                booleano("DADOS_AMOSTRA", false),
		Conexoes:               inteiro("DADOS_CONEXOES", 2),
		EspacoEntreRequisicoes: duracao("DADOS_ESPACO_REQUISICOES", 2500*time.Millisecond),
		DiscoBancoGB:           inteiro("DADOS_DISCO_MINIMO_GB", 70),
		TempoBusca:             duracao("DADOS_TEMPO_BUSCA", 4*time.Second),
		EsperaPublicacao:       duracao("DADOS_ESPERA_PUBLICACAO", 30*time.Minute),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL não definida")
	}
	if c.Token == "" {
		return c, errors.New("DADOS_TOKEN não definido")
	}
	if len(c.Token) < 24 {
		return c, errors.New("DADOS_TOKEN curto demais; gere com: openssl rand -hex 32")
	}
	if c.Conexoes < 1 || c.Conexoes > 4 {
		return c, errors.New("DADOS_CONEXOES deve ficar entre 1 e 4")
	}
	ufs, err := listaUFs(os.Getenv("DADOS_UFS"))
	if err != nil {
		return c, err
	}
	c.UFs = ufs
	return c, nil
}

func listaUFs(v string) ([]string, error) {
	vistos := map[string]bool{}
	saida := []string{}
	for _, p := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		uf := strings.ToUpper(strings.TrimSpace(p))
		if !reUF.MatchString(uf) {
			return nil, fmt.Errorf("DADOS_UFS inválida: %q não é uma UF", p)
		}
		if !vistos[uf] {
			vistos[uf] = true
			saida = append(saida, uf)
		}
	}
	sort.Strings(saida)
	return saida, nil
}

// enderecoRegimes aceita "desligado" para tirar a fonte dos regimes do ciclo.
func enderecoRegimes(u string) string {
	if strings.EqualFold(u, "desligado") {
		return ""
	}
	return comBarra(u)
}

func comBarra(u string) string {
	if u == "" || strings.HasSuffix(u, "/") {
		return u
	}
	return u + "/"
}

func texto(nome, padrao string) string {
	if v := strings.TrimSpace(os.Getenv(nome)); v != "" {
		return v
	}
	return padrao
}

func inteiro(nome string, padrao int) int {
	if v := strings.TrimSpace(os.Getenv(nome)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return padrao
}

func booleano(nome string, padrao bool) bool {
	if v := strings.TrimSpace(os.Getenv(nome)); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return padrao
}

func duracao(nome string, padrao time.Duration) time.Duration {
	if v := strings.TrimSpace(os.Getenv(nome)); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= 0 {
			return d
		}
	}
	return padrao
}
