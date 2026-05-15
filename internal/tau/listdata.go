package tau

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"sagu.hiragi.com/internal/tau/db"
)

func ListGrid(r *http.Request, pk string, sql string, paramSql []any, fields []string) (map[string]any, error) {
	//filters := tau.PMapStr(r, "filters")
	cols := PSliceStr(r, "cols")
	order := PStr(r, "order")
	page := PInt(r, "page")
	size := PInt(r, "size")
	sort := PStr(r, "sort")

	if !slices.Contains(fields, sort) {
		return nil, errors.New("COLUNA DE ORDENAÇÃO INVÁLIDA")
	}

	if (order != "desc") && (order != "asc") {
		return nil, errors.New("MODO DE ORDENAÇÃO INVÁLIDO")
	}

	fieldsTxt := ""
	for _, name := range fields {
		if name == pk || slices.Contains(cols, name) {
			if fieldsTxt != "" {
				fieldsTxt += ", "
			}
			fieldsTxt += name
		}
	}

	var sqlList, sqlCount string

	sqlList = strings.ReplaceAll(sql, "{fields}", fieldsTxt)
	sqlCount = strings.ReplaceAll(sql, "{fields}", "count(*) as qtd")
	sqlList = fmt.Sprintf("%s order by %s %s limit %d offset %d", sqlList, sort, order, size, (page-1)*size)

	rows, err := db.GetAll(sqlList, paramSql...)
	if err != nil {
		return nil, err
	}

	count, _ := db.GetInt(sqlCount, paramSql...)

	return map[string]any{
		"count": count,
		"rows":  rows,
		"size":  size,
		"page":  page,
	}, nil
}
