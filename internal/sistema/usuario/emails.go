package sistema_usuario

import (
	"net/http"
	"net/mail"
	"strings"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func emailsEnviar(w http.ResponseWriter, r *http.Request) error {
	embrapa_id := tau.PInt(r, "auth_embrapa")
	assunto := tau.PStr(r, "assunto")
	corpo := tau.PStr(r, "corpo")
	para := tau.PStr(r, "para")
	email := tau.PStr(r, "email")

	// Tira o acento senão o e-mail não é enviado
	var remover = strings.NewReplacer(
		"á", "a", "à", "a", "ã", "a", "â", "a", "ä", "a",
		"é", "e", "ê", "e", "è", "e", "ë", "e",
		"í", "i", "ì", "i", "ï", "i",
		"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
		"ú", "u", "ù", "u", "ü", "u",
		"ç", "c",
		"Á", "A", "À", "A", "Ã", "A", "Â", "A",
		"É", "E", "Ê", "E",
		"Í", "I",
		"Ó", "O", "Ô", "O", "Õ", "O",
		"Ú", "U",
		"Ç", "C",
	)
	para = remover.Replace(para)

	_, err := mail.ParseAddress(email)
	if err != nil {
		return tau.Error(w, "E-mail inválido.", err)
	}

	copia, err := db.GetString("select e.email_copia from sis.embrapas e where id=$1", embrapa_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar o e-mail para enviar a cópia.", err)
	}
	_, err = mail.ParseAddress(copia)
	if err != nil {
		return tau.Error(w, "E-mail de cópia inválido.", err)
	}

	corpo += `<br><br><hr>Importante: esta é uma mensagem gerada automaticamente e não deve ser respondida.<br>
<b>Sistema Administrativo de Gestão de Unidade - Sagu</b>`

	err = tau.SendMail([]string{para + "<" + email + ">"}, "[Sagu] - "+assunto, corpo, []string{}, []string{copia})
	if err != nil {
		return tau.Error(w, "Erro ao enviar o E-mail.", err)
	}

	return tau.Success(w, "E-mail enviado")
}
func emailsUsuario(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "usuario_id")

	dados, err := db.GetRow("select u.nome, u.email from usr.usuarios u where u.id=$1", usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do usuário.", err)
	}

	return tau.Data(w, dados)
}

func EmailsRouters() {
	tau.Handle("/sistema/usuario/emails.usuario", emailsUsuario)
	tau.Handle("/sistema/usuario/emails.enviar", emailsEnviar)
}
