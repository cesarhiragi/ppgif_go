package sistema_admin

import (
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func errosListar(w http.ResponseWriter, r *http.Request) error {
	field := tau.PStr(r, "field")
	value := tau.PStr(r, "value")

	where := ""
	paramSql := []any{}

	if value != "" {
		where = " where unaccent(" + field + ") ilike unaccent($1)"
		paramSql = append(paramSql, "%"+value+"%")
	}

	sql := `select {fields} from (select e.id, u.nome as usuario, e.detalhes, e.data, e.rota, e.ip from usr.erros e
	left join usr.usuarios u on u.id=e.usuario_id		
	) as tbl` + where

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "usuario", "detalhes", "data", "ip", "rota"})
	if err == nil {
		tau.Data(w, data)
	}
	return err
}

func errosApagarTodos(w http.ResponseWriter, r *http.Request) error {
	err := db.Execute(r, "delete from usr.erros")
	if err == nil {
		return tau.Success(w, "Erros removidos.")
	}
	return tau.Error(w, "Erro inesperado.", err)
}

func ErrosRouters() {
	tau.Handle("/sistema/admin/erros.listar", errosListar)
	tau.Handle("/sistema/admin/erros.apagarTodos", errosApagarTodos)
}
