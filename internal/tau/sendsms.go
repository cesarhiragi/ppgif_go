package tau

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"sagu.hiragi.com/configs"
)

func SendSMS(to string, message string) error {
	var cfg = configs.GetSMS()

	url_get := cfg.Url
	url_get += "&login=" + cfg.Login
	url_get += "&token=" + cfg.Token
	url_get += "&numero=" + to
	url_get += "&msg=" + url.QueryEscape(message)

	resp, err := http.Get(url_get)
	if err != nil {
		return fmt.Errorf("ERRO NA REQUISICAO: %s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ERRO NA RESPOSTA: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil || len(body) == 0 {
		return fmt.Errorf("ERRO AO LER A RESPOSTA: %s", err)
	}

	var res map[string]any
	if err := json.Unmarshal(body, &res); err != nil {
		return fmt.Errorf("ERRO AO DECODIFICAR O JSON: %s", err)
	}

	if res["status"] != "success" {
		return fmt.Errorf("ERRO APISMS: %s", res["cause"])
	}

	return nil
}
