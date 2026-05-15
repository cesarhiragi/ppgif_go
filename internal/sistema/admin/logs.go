package sistema_admin

import (
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func logsListar(w http.ResponseWriter, r *http.Request) error {
	field := tau.PStr(r, "field")
	value := tau.PStr(r, "value")

	where := ""
	paramSql := []any{}

	if value != "" {
		where = " where unaccent(" + field + ") ilike unaccent($1)"
		paramSql = append(paramSql, "%"+value+"%")
	}

	sql := `select {fields} from (select l.id, u.nome as usuario, a.nome as admin, l.data, l.rota, l.ip from usr.logs l
	left join usr.usuarios u on u.id=l.usuario_id
	left join usr.usuarios a on a.id=l.admin_id	
	) as tbl` + where

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "usuario", "admin", "data", "ip", "rota"})
	if err == nil {
		return tau.Data(w, data)
	}
	return tau.Error(w, "Erro ao pegar a lista de erros.", err)
}

func logsDetalhes(w http.ResponseWriter, r *http.Request) error {
	log_id := tau.PInt(r, "log_id")

	dados, err := db.GetRow(`select
l.id, u.nome as usuario, a.nome as administrador, l.ip, l.data, l.rota, l.post
from usr.logs l
inner join usr.usuarios u on u.id=l.usuario_id
left join usr.usuarios a on a.id=l.admin_id
where l.id=$1`, log_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar as informações do log.", err)
	}

	return tau.Data(w, dados)
}

func LogsRouters() {
	tau.Handle("/sistema/admin/logs.listar", logsListar)
	tau.Handle("/sistema/admin/logs.detalhes", logsDetalhes)
}
