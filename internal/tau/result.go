package tau

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func Data(w http.ResponseWriter, data any) error {
	res, err := json.Marshal(map[string]any{
		"result": "SUC",
		"data":   data,
	})

	if err != nil {
		return Error(w, "Erro ao transformar o resultado em string.", err)
	}

	w.Write(res)
	return nil
}

func Success(w http.ResponseWriter, message string) error {
	w.Write([]byte("{\"result\": \"SUC\", \"data\": " + strconv.Quote(message) + "}"))
	return nil
}

func Error(w http.ResponseWriter, message string, err error) error {
	if err != nil {
		message += "\nDetalhes do erro: " + err.Error()
	}
	w.Write([]byte("{\"result\": \"ERR\", \"data\": " + strconv.Quote(message) + "}"))
	return err
}
