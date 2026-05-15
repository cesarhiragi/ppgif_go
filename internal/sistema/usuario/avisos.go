package sistema_usuario

import (
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func avisosLer(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")

	dados, err := db.GetRow(`select a.id, u.nome as emissor, a.mensagem, a.enviado
from usr.avisos a
inner join usr.usuarios u on u.id=a.de_id
where visualizado is null and a.para_id=$1
order by enviado`, usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do aviso.", err)
	}

	return tau.Data(w, dados)
}

func AvisosRouters() {
	tau.Handle("/sistema/usuario/avisos.ler", avisosLer)
}
