package tau

import (
	"encoding/base64"
	"fmt"
	"mime"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"

	"sagu.hiragi.com/configs"
)

func SendMail(to []string, subject string, html string, file []string, cc []string) error {
	cfg := configs.GetSMTP()

	boundary := "hti-boundary-separador"

	headers := make(map[string]string)
	headers["From"] = cfg.User
	headers["To"] = strings.Join(to, ", ")
	headers["Cc"] = strings.Join(cc, ", ")
	headers["Subject"] = "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?="
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "multipart/mixed; boundary=" + boundary

	var body strings.Builder

	for k, v := range headers {
		fmt.Fprintf(&body, "%s: %s\r\n", k, v)
	}
	body.WriteString("\r\n")

	body.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	body.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n")
	body.WriteString("Content-Transfer-Encoding: 7bit\r\n\r\n")
	body.WriteString(html + "\r\n\r\n")

	for _, filename := range file {
		anexo, err := os.ReadFile(filename)
		if err != nil {
			return fmt.Errorf("ERRO AO LER O ARQUIVO %s: %w", filename, err)
		}
		encoded := base64.StdEncoding.EncodeToString(anexo)

		ext := filepath.Ext(filename)
		mimeType := mime.TypeByExtension(ext)

		body.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		body.WriteString("Content-Type: " + mimeType + "\r\n")
		body.WriteString("Content-Transfer-Encoding: base64\r\n")
		body.WriteString("Content-Disposition: attachment; filename=\"" + filepath.Base(filename) + "\"\r\n\r\n")

		for i := 0; i < len(encoded); i += 76 {
			end := i + 76
			if end > len(encoded) {
				end = len(encoded)
			}
			body.WriteString(encoded[i:end] + "\r\n")
		}
	}
	body.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	auth := smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)
	err := smtp.SendMail(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), auth, cfg.User, to, []byte(body.String()))
	if err != nil {
		return fmt.Errorf("ERRO AO ENVIAR E-MAIL: %w", err)
	}

	return nil

}
