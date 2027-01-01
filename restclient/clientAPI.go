package restclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type API struct {
	baseURL string
	client  *http.Client
}

func (a *API) doJSON(
	ctx context.Context,
	method string,
	endpoint string,
	input interface{},
	output interface{},
) error {
	var body io.Reader

	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return fmt.Errorf("erro ao serializar requisição: %w", err)
		}
		body = bytes.NewReader(data)
	}

	reqURL := strings.TrimRight(a.baseURL, "/") + "/" + strings.TrimLeft(endpoint, "/")

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		reqURL,
		body,
	)
	if err != nil {
		return fmt.Errorf("erro ao criar requisição: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("erro ao executar requisição: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {

		// Limita a leitura para não carregar uma resposta enorme na memória.
		data, readErr := io.ReadAll(
			io.LimitReader(resp.Body, 4<<10),
		)
		if readErr != nil {
			return fmt.Errorf(
				"%s %s retornou %s; erro ao ler resposta: %w",
				method, endpoint, resp.Status, readErr,
			)
		}

		return fmt.Errorf(
			"%s %s retornou %s: %s",
			method,
			endpoint,
			resp.Status,
			strings.TrimSpace(string(data)),
		)
	}

	if output == nil || resp.StatusCode == http.StatusNoContent {
		// Consome o body para favorecer o reaproveitamento da conexão.
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
		return fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return nil
}
