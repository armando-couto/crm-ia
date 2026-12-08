package carga

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// A pasta da Receita é publicada no dados.gov.br como recurso do conjunto
// do CNPJ, com o link de compartilhamento do Nextcloud
// (https://arquivos.receitafederal.gov.br/index.php/s/{TOKEN}). A carga usa o
// WebDAV público do mesmo compartilhamento.
var reCompartilhamento = regexp.MustCompile(`^https://arquivos\.receitafederal\.gov\.br/(?:index\.php/s|s|public\.php/dav/files)/([A-Za-z0-9]+)/?`)

// RecursoCatalogo é um recurso de um conjunto do dados.gov.br.
type RecursoCatalogo struct {
	Titulo string `json:"titulo"`
	Name   string `json:"name"`
	Link   string `json:"link"`
	URL    string `json:"url"`
}

// enderecoCNPJ devolve a pasta WebDAV do CNPJ. Sem DADOS_CNPJ_URL e com a
// chave do dados.gov.br, pergunta ao catálogo; qualquer falha cai no endereço
// configurado (o padrão conferido em 22/11/2026), sem parar a carga.
func (s *Servico) enderecoCNPJ(ctx context.Context) string {
	if s.cfg.CNPJURLFixa || s.cfg.ChaveDadosGovBR == "" || s.cfg.CatalogoCNPJ == "" {
		return s.cfg.CNPJURL
	}
	u, err := PastaCNPJNoCatalogo(ctx, http.DefaultClient, s.cfg.CatalogoCNPJ, s.cfg.ChaveDadosGovBR)
	if err != nil {
		slog.Warn("catálogo do dados.gov.br indisponível; uso o endereço configurado", "erro", err, "endereco", s.cfg.CNPJURL)
		return s.cfg.CNPJURL
	}
	if u != s.cfg.CNPJURL {
		slog.Info("pasta do CNPJ localizada pelo dados.gov.br", "endereco", u)
	}
	return u
}

// enderecoRegimes devolve a pasta WebDAV dos regimes tributários, pela mesma
// regra do CNPJ (recurso "Regimes Tributários" do mesmo conjunto). Vazio
// desliga a fonte.
func (s *Servico) enderecoRegimes(ctx context.Context) string {
	if s.cfg.RegimesURLFixa || s.cfg.ChaveDadosGovBR == "" || s.cfg.CatalogoCNPJ == "" {
		return s.cfg.RegimesURL
	}
	recursos, err := RecursosDoCatalogo(ctx, http.DefaultClient, s.cfg.CatalogoCNPJ, s.cfg.ChaveDadosGovBR)
	u := ""
	if err == nil {
		u, err = EscolherPastaRegimes(recursos)
	}
	if err != nil {
		slog.Warn("regimes tributários não localizados no dados.gov.br; uso o endereço configurado", "erro", err, "endereco", s.cfg.RegimesURL)
		return s.cfg.RegimesURL
	}
	return u
}

// PastaCNPJNoCatalogo lê o conjunto de dados no Portal de Dados Abertos e
// devolve a pasta WebDAV do recurso "Inscrições no CNPJ".
func PastaCNPJNoCatalogo(ctx context.Context, hc *http.Client, catalogo, chave string) (string, error) {
	recursos, err := RecursosDoCatalogo(ctx, hc, catalogo, chave)
	if err != nil {
		return "", err
	}
	return EscolherPastaCNPJ(recursos)
}

// PastaRegimesNoCatalogo devolve a pasta WebDAV do recurso "Regimes
// Tributários" do mesmo conjunto.
func PastaRegimesNoCatalogo(ctx context.Context, hc *http.Client, catalogo, chave string) (string, error) {
	recursos, err := RecursosDoCatalogo(ctx, hc, catalogo, chave)
	if err != nil {
		return "", err
	}
	return EscolherPastaRegimes(recursos)
}

// RecursosDoCatalogo lê os recursos do conjunto de dados no Portal de Dados
// Abertos (a API exige a chave gratuita).
func RecursosDoCatalogo(ctx context.Context, hc *http.Client, catalogo, chave string) ([]RecursoCatalogo, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogo, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("chave-api-dados-abertos", chave)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dados.gov.br respondeu %d", resp.StatusCode)
	}
	var corpo struct {
		Resources []RecursoCatalogo `json:"resources"`
		Recursos  []RecursoCatalogo `json:"recursos"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&corpo); err != nil {
		return nil, fmt.Errorf("resposta do dados.gov.br: %w", err)
	}
	return append(corpo.Resources, corpo.Recursos...), nil
}

func pastaDoRecurso(r RecursoCatalogo) string {
	link := strings.TrimSpace(r.Link)
	if link == "" {
		link = strings.TrimSpace(r.URL)
	}
	m := reCompartilhamento.FindStringSubmatch(link)
	if m == nil {
		return ""
	}
	return "https://arquivos.receitafederal.gov.br/public.php/dav/files/" + url.PathEscape(m[1]) + "/"
}

// EscolherPastaRegimes escolhe o recurso da Receita cujo título fala em
// regime.
func EscolherPastaRegimes(recursos []RecursoCatalogo) (string, error) {
	for _, r := range recursos {
		if pasta := pastaDoRecurso(r); pasta != "" && strings.Contains(strings.ToLower(r.Titulo+" "+r.Name), "regime") {
			return pasta, nil
		}
	}
	return "", errors.New("conjunto do CNPJ sem o recurso dos regimes tributários")
}

// EscolherPastaCNPJ prefere o recurso cujo título fala em inscrições
// (o outro compartilhamento da Receita no conjunto é o de regimes tributários).
func EscolherPastaCNPJ(recursos []RecursoCatalogo) (string, error) {
	var reserva string
	for _, r := range recursos {
		pasta := pastaDoRecurso(r)
		if pasta == "" {
			continue
		}
		titulo := strings.ToLower(r.Titulo + " " + r.Name)
		if strings.Contains(titulo, "inscri") {
			return pasta, nil
		}
		if reserva == "" && !strings.Contains(titulo, "regime") {
			reserva = pasta
		}
	}
	if reserva != "" {
		return reserva, nil
	}
	return "", errors.New("conjunto do CNPJ sem recurso da Receita")
}
