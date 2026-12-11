package interage

import (
	"context"
	"iter"
	"time"
)

// SurveysService cobre as pesquisas de satisfação (/surveys) e as respostas
// (/surveys/responses).
type SurveysService struct{ c *httpClient }

// ListSurveysParams filtra a lista de pesquisas (ordem de nome).
type ListSurveysParams struct {
	// Kind: nps, csat, ces ou standard.
	Kind string `query:"kind"`
	// Type: chat ou voice.
	Type string `query:"type"`
	// Active: só as ativas (true) ou só as inativas (false); nil = todas.
	Active *bool `query:"active"`
	// Search: trecho do nome.
	Search string `query:"search"`
	Paging
}

// List devolve uma página de pesquisas.
func (s *SurveysService) List(ctx context.Context, p ListSurveysParams) (*Page[Survey], error) {
	return lista[Survey](ctx, s.c, rotaPesquisas.caminho(), montarQuery(p))
}

// All percorre todas as pesquisas do filtro.
func (s *SurveysService) All(ctx context.Context, p ListSurveysParams) iter.Seq2[Survey, error] {
	return todos(ctx, func(ctx context.Context, cursor string) (*Page[Survey], error) {
		p.Cursor = cursor
		return s.List(ctx, p)
	})
}

// GetSurveyParams é o período dos números da pesquisa. Sem período, os últimos 30 dias; só
// com um dos lados, 30 dias a partir dele (ou até ele). Até 12 meses.
type GetSurveyParams struct {
	From time.Time `query:"from"`
	To   time.Time `query:"to"`
}

// Get devolve a pesquisa com os números do período (enviadas, respondidas, média, NPS, CSAT).
func (s *SurveysService) Get(ctx context.Context, id string, p GetSurveyParams) (*SurveyDetail, error) {
	var out SurveyDetail
	if err := s.c.get(ctx, rotaPesquisa.caminho(id), montarQuery(p), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSurveyResponsesParams filtra as respostas. From e To são obrigatórios (até 3 meses; To é
// exclusivo).
type ListSurveyResponsesParams struct {
	From time.Time `query:"from"`
	To   time.Time `query:"to"`
	// SurveyID: id da pesquisa (Surveys.List).
	SurveyID string `query:"survey_id"`
	// Kind: nps, csat, ces ou standard.
	Kind string `query:"kind"`
	// Status: sent, answered, expired ou invalid.
	Status string `query:"status"`
	// Score: nota exata. MinScore e MaxScore: faixa de notas.
	Score    *int `query:"score"`
	MinScore *int `query:"min_score"`
	MaxScore *int `query:"max_score"`
	// Channel: whatsapp, instagram, facebook, webchat, voice…
	Channel string `query:"channel"`
	// Phone: trecho do telefone do contato.
	Phone string `query:"phone"`
	Paging
}

// ListResponses devolve uma página de respostas, da mais recente para a mais antiga.
func (s *SurveysService) ListResponses(ctx context.Context, p ListSurveyResponsesParams) (*Page[SurveyResponse], error) {
	return lista[SurveyResponse](ctx, s.c, rotaRespostas.caminho(), montarQuery(p))
}

// AllResponses percorre todas as respostas do filtro.
func (s *SurveysService) AllResponses(ctx context.Context, p ListSurveyResponsesParams) iter.Seq2[SurveyResponse, error] {
	return todos(ctx, func(ctx context.Context, cursor string) (*Page[SurveyResponse], error) {
		p.Cursor = cursor
		return s.ListResponses(ctx, p)
	})
}

// GetResponse devolve a resposta com o comentário (texto e link temporário do áudio).
func (s *SurveysService) GetResponse(ctx context.Context, id string) (*SurveyResponseDetail, error) {
	var out SurveyResponseDetail
	if err := s.c.get(ctx, rotaResposta.caminho(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
