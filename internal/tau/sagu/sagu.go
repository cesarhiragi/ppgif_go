package sagu

import (
	"time"

	"sagu.hiragi.com/internal/tau/db"
)

func AtividadePermissao(atividade_id int, usuario_id int, permissao string) bool {
	qtd, err := db.GetInt("select count(*) as qtd from fin.atividades a where a.id=$1 and (a.responsavel_id=$2 or a.id in (select atividade_id from fin.permissoes p where p.usuario_id=$2 and p.tipo_permissao_id=$3))", atividade_id, usuario_id, permissao)
	if err != nil {
		return false
	}
	return qtd == 1
}

func AtividadeSaldo(atividade_id int, categoria_id string) float64 {
	ano := time.Now().Year()

	saldo, err := db.GetFloat(`select
coalesce(sum(p.valor), 0) as saldo
from fin.parcelas p
inner join fin.transacoes t on t.id=p.transacao_id
inner join fin.elementos e on e.id=t.elemento_id
inner join fin.naturezas n on n.id=e.natureza_id
where t.atividade_id=$1 and n.categoria_id=$2 and extract(year from t.data)=$3`, atividade_id, categoria_id, ano)
	if err != nil {
		return 0
	}
	return saldo
}

func AtividadeOrigem(atividade_id int, categoria_id string, valor float64) (int, error) {
	ano := time.Now().Year()

	origem_id, err := db.GetInt(`select
p.origem_id
from fin.parcelas p
inner join fin.transacoes t on t.id=p.transacao_id
inner join fin.elementos e on e.id=t.elemento_id
inner join fin.naturezas n on n.id=e.natureza_id
where t.atividade_id=$1 and n.categoria_id=$2 and extract(year from t.data)=$3
group by p.origem_id
having coalesce(sum(p.valor), 0)>$4
order by coalesce(sum(p.valor), 0) desc
limit 1`, atividade_id, categoria_id, ano, valor)
	if err != nil {
		return 0, err
	}

	return int(origem_id), nil
}
