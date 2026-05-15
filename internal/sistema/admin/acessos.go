package sistema_admin

import (
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func acessosListar(w http.ResponseWriter, r *http.Request) error {
	field := tau.PStr(r, "field")
	value := tau.PStr(r, "value")

	where := ""
	paramSql := []any{}

	if value != "" {
		where = " where unaccent(" + field + ") ilike unaccent($1)"
		paramSql = append(paramSql, "%"+value+"%")
	}

	sql := `select {fields} from (select a.id, u.nome as usuario, a.navegador, a.data, a.ip from usr.acessos a
	left join usr.usuarios u on u.id=a.usuario_id		
	) as tbl` + where

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "usuario", "navegador", "data", "ip"})
	if err == nil {
		tau.Data(w, data)
	}
	return err
}

func acessosEmbrapas(w http.ResponseWriter, r *http.Request) error {
	lista, err := db.GetAll(`select
e.id, e.nome, e.sigla, e.cnpj, c.nome as cidade, u.sigla as uf, e.latitude, e.longitude
from sis.embrapas e
inner join sis.cidades c on c.id=e.cidade_id
inner join sis.ufs u on u.id=c.uf_id
order by e.nome`)
	if err != nil {
		return tau.Error(w, "Erro ao pegar a lista de unidades da Embrapa.", err)
	}

	return tau.Data(w, lista)
}

func acessosOperacoesUnidade(w http.ResponseWriter, r *http.Request) error {
	periodo := tau.PStr(r, "periodo")
	sql := ""

	switch periodo {
	case "hora":
		sql = `select 
embrapa_id, date_trunc('hour', data) as periodo,
split_part(rota, '/', 2) as modulo,
count(l.id) as acoes,
count(distinct l.usuario_id) as usuarios
from usr.logs l
inner join sis.embrapas e on e.id=l.embrapa_id
where date_trunc('day', data)=date_trunc('day', now())
group by embrapa_id, periodo, modulo`
	case "dia":
		sql = `select 
embrapa_id, date_trunc('day', data) as periodo,
split_part(rota, '/', 2) as modulo,
count(l.id) as acoes,
count(distinct l.usuario_id) as usuarios
from usr.logs l
inner join sis.embrapas e on e.id=l.embrapa_id
where data::date>=(now() - interval '30 days')::date
group by embrapa_id, periodo, modulo`
	case "mes":
		sql = `select 
embrapa_id, date_trunc('month', data) as periodo,
split_part(rota, '/', 2) as modulo,
count(l.id) as acoes,
count(distinct l.usuario_id) as usuarios
from usr.logs l
inner join sis.embrapas e on e.id=l.embrapa_id
where data::date>=(now() - interval '1 year')::date
group by embrapa_id, periodo, modulo`
	case "ano":
		sql = `select 
embrapa_id, date_trunc('year', data) as periodo,
split_part(rota, '/', 2) as modulo,
count(l.id) as acoes,
count(distinct l.usuario_id) as usuarios
from usr.logs l
inner join sis.embrapas e on e.id=l.embrapa_id
group by embrapa_id, periodo, modulo`
	}

	lista, err := db.GetAll(sql)
	if err != nil {
		return tau.Error(w, "Erro ao pegar o número de operações.", err)
	}

	return tau.Data(w, lista)
}

func AcessosRouters() {
	tau.Handle("/sistema/admin/acessos.listar", acessosListar)
	tau.Handle("/sistema/admin/acessos.embrapas", acessosEmbrapas)
	tau.Handle("/sistema/admin/acessos.operacoesUnidade", acessosOperacoesUnidade)
}
