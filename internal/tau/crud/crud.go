package crud

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"sagu.hiragi.com/configs"
	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

const (
	STRING  = 0
	INT     = 1
	DATE    = 2
	FILE    = 3
	FIND    = 4
	OPTION  = 5
	FLOAT   = 6
	BOOLEAN = 7
)

type Field struct {
	Type           int
	Crud           string
	Default        string
	Sql            string
	SqlText        string
	FileSizeColumn string
	FileNameColumn string
	Change         string
	Nullable       bool
}

type CallbackCrud func(w http.ResponseWriter, r *http.Request) error

type DefaultValues struct {
	Field string
	Value any
}

type Table struct {
	Name           string
	Pk             string
	Fields         map[string]Field
	SQLUnify       string
	SQLList        string
	SQLRetrieve    string
	SQLTitle       string
	DefaultValues  []DefaultValues
	OnBeforeCreate CallbackCrud
	OnAfterCreate  CallbackCrud

	OnBeforeDelete CallbackCrud
	OnBeforeUpdate CallbackCrud
}

func (c Table) main(w http.ResponseWriter, _ *http.Request) error {
	dados := map[string]any{}
	var err error

	for field, info := range c.Fields {
		d := map[string]any{
			"crud":   info.Crud,
			"change": info.Change,
		}
		if strings.Contains(info.Crud, "F") {
			if info.Type == OPTION {
				sql := strings.ReplaceAll(info.Sql, "{filter}", "'-1'")
				d["options"], err = db.GetAll(sql)
				if err != nil {
					return tau.Error(w, "Erro ao pagar as opções do campo \""+field+"\"", err)
				}
			}
		}
		dados[field] = d
	}

	return tau.Data(w, dados)
}

func (c Table) data(t string, id string) (map[string]any, error) {
	fields := ""
	for field, info := range c.Fields {
		if field == c.Pk || strings.Contains(info.Crud, t) {
			if fields != "" {
				fields += ", "
			}
			fields += field
		}
	}

	var sql string
	if c.SQLRetrieve != "" {
		sql = strings.Replace(c.SQLRetrieve, "{fields}", fields, 1)
	} else {
		sql = fmt.Sprintf("select %s from %s where %s=$1", fields, c.Name, c.Pk)
	}

	return db.GetRow(sql, id)
}

func (c Table) create(w http.ResponseWriter, r *http.Request) error {
	if c.OnBeforeCreate != nil {
		err := c.OnBeforeCreate(w, r)
		if err != nil {
			return tau.Error(w, "Erro a inserir o registro.", err)
		}
	}

	// verifica as chaves únicas
	rows, err := db.GetAll(`select string_agg(attname, '||') as column_name
	from pg_constraint c 	
	join pg_attribute a on a.attrelid=c.conrelid and a.attnum=any(c.conkey)
	where conrelid=$1::regclass and contype in ('u', 'p')
	group by conname`, c.Name)
	if err != nil {
		return tau.Error(w, "Erro ao listar os campos únicos.", err)
	}
	for _, row := range rows {
		cols := strings.Split(db.Str(row["column_name"]), "||")

		aviso := ""

		where := ""
		param := []any{}
		for _, col := range cols {
			value := tau.PStr(r, col)
			if value == "" {
				for _, d := range c.DefaultValues {
					if d.Field == col {
						if where != "" {
							where += " and "

							aviso += ", "
						}
						param = append(param, d.Value)
						where += fmt.Sprintf("%s=$%d", col, len(param))

						aviso += fmt.Sprintf("%s = %v", col, d.Value)
					}
				}
			} else {
				if where != "" {
					where += " and "

					aviso += ", "
				}
				param = append(param, value)
				where += fmt.Sprintf("%s=$%d", col, len(param))

				aviso += col + " = " + value
			}
		}

		if where != "" {
			sql := fmt.Sprintf("select count(*) as qtd from %s where %s", c.Name, where)
			qtd, err := db.GetInt(sql, param...)
			if err != nil {
				return tau.Error(w, "Erro ao verificar os campos únicos", err)
			}
			if qtd > 0 {
				txt := "Já existe registro com esses dados: " + aviso
				return tau.Error(w, "Não é possível inserir o registro.", errors.New(txt))
			}
		}
	}

	fields := ""
	values := ""
	i := 1
	param := []any{}
	for field, info := range c.Fields {
		if strings.Contains(info.Crud, "C") && info.Change == "" {
			if info.Type == FILE {
				file, err := tau.Upload(r, field, "")

				if err != nil {
					return tau.Error(w, "Erro no upload do arquivo.", err)
				}
				if values != "" {
					fields += ", "
					values += ", "
				}
				fields += field
				values += "$" + strconv.Itoa(i)
				param = append(param, file.Filename)
				i++

				if info.FileSizeColumn != "" {
					fields += ", "
					values += ", "
					fields += info.FileSizeColumn
					values += "$" + strconv.Itoa(i)
					param = append(param, file.Size)
					i++
				}

				if info.FileNameColumn != "" {
					fields += ", "
					values += ", "
					fields += info.FileNameColumn
					values += "$" + strconv.Itoa(i)

					param = append(param, file.OriginalName)
					i++
				}
			} else {
				if values != "" {
					fields += ", "
					values += ", "
				}
				fields += field
				values += "$" + strconv.Itoa(i)

				v := tau.PStr(r, field)
				if (v == "") && info.Nullable {
					param = append(param, nil)
				} else {
					param = append(param, v)
				}

				i++
			}
		}
	}

	for _, d := range c.DefaultValues {
		fields += ", " + d.Field
		values += ", $" + strconv.Itoa(i)
		param = append(param, d.Value)
		i++
	}

	sql := "insert into " + c.Name + " (" + fields + ") values (" + values + ")"
	err = db.Execute(r, sql, param...)
	if err == nil {
		if c.OnAfterCreate != nil {
			err = c.OnAfterCreate(w, r)
			if err != nil {
				return tau.Error(w, "Erro a inserir o registro.", err)
			}
		}
		return tau.Success(w, "Registro adicionado.")
	}

	return tau.Error(w, "Erro a inserir o registro.", err)
}

func (c Table) createForm(w http.ResponseWriter, _ *http.Request) error {
	dados := map[string]any{}
	var err error

	for field, info := range c.Fields {
		if strings.Contains(info.Crud, "C") {
			if info.Type == OPTION {
				sql := strings.ReplaceAll(info.Sql, "{filter}", "'-1'")
				dados[field], err = db.GetAll(sql)
				if err != nil {
					return tau.Error(w, "Erro ao pagar as opções do campo \""+field+"\"", err)
				}
			}
		}
	}

	return tau.Data(w, dados)
}

func (c Table) updateForm(w http.ResponseWriter, r *http.Request) error {
	id := tau.PStr(r, "id")

	res, err := c.data("U", id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do registro.", err)
	}

	filters := map[string]string{}
	for name, value := range res {
		field := c.Fields[name]
		if field.Change != "" {
			filters[field.Change] = fmt.Sprint(value)
		}
	}

	for name, value := range res {
		field := c.Fields[name]
		switch field.Type {
		case FIND:
			id := db.Int(value)
			text, err := db.GetString(field.SqlText, id)
			if err != nil {
				if err != sql.ErrNoRows {
					return tau.Error(w, "Erro ao pegar o campo texto do campo "+name+".", err)
				}
				text = ""
				id = 0
			}
			res[name] = map[string]any{
				"text":  text,
				"value": id,
			}
		case OPTION:
			// Forma de não gerar erro no SQL e funcionar para string e int
			filtro := "-1"
			if strings.Contains(field.Sql, "{filter}") {
				filtro = filters[name]
			}

			sql := strings.ReplaceAll(field.Sql, "{filter}", "'"+filtro+"'")

			options, err := db.GetAll(sql)
			if err != nil {
				return tau.Error(w, "Erro ao pagar as opções do campo \""+name+"\"", err)
			}

			if filtro == "-1" {
				filtro = ""
			}
			res[name] = map[string]any{
				"value":   value,
				"options": options,
				"filter":  filtro,
			}
		default:
			res[name] = map[string]any{
				"value": value,
			}
		}
	}

	return tau.Data(w, res)
}

func (c Table) update(w http.ResponseWriter, r *http.Request) error {
	if c.OnBeforeUpdate != nil {
		err := c.OnBeforeUpdate(w, r)
		if err != nil {
			return tau.Error(w, "Erro ao atualizar o registro.", err)
		}
	}

	// verifica as chaves únicas
	rows, err := db.GetAll(`select string_agg(attname, '||') as column_name
	from pg_constraint c 	
	join pg_attribute a on a.attrelid=c.conrelid and a.attnum=any(c.conkey)
	where conrelid=$1::regclass and contype in ('u', 'p')
	group by conname`, c.Name)
	if err != nil {
		return tau.Error(w, "Erro ao listar os campos únicos.", err)
	}
	for _, row := range rows {
		cols := strings.Split(db.Str(row["column_name"]), "||")

		aviso := ""

		where := ""
		param := []any{tau.PStr(r, c.Pk)}
		for _, col := range cols {
			value := tau.PStr(r, col)
			if value == "" {
				for _, d := range c.DefaultValues {
					if d.Field == col {
						if where != "" {
							where += " and "

							aviso += ", "
						}
						param = append(param, d.Value)
						where += fmt.Sprintf("%s=$%d", col, len(param))

						aviso += fmt.Sprintf("%s = %v", col, d.Value)
					}
				}
			} else {
				if where != "" {
					where += " and "

					aviso += ", "
				}
				param = append(param, value)
				where += fmt.Sprintf("%s=$%d", col, len(param))

				aviso += col + " = " + value
			}
		}

		if where != "" {
			sql := fmt.Sprintf("select count(*) as qtd from %s where %s<>$1 and %s", c.Name, c.Pk, where)
			qtd, err := db.GetInt(sql, param...)

			if err != nil {
				return tau.Error(w, "Erro ao verificar os campos únicos", err)
			}
			if qtd > 0 {
				txt := "Já existe registro com esses dados: " + aviso
				return tau.Error(w, "Não é possível alterar o registro.", errors.New(txt))
			}
		}
	}

	fields := ""
	i := 1
	param := []any{}
	for field, info := range c.Fields {
		if strings.Contains(info.Crud, "U") && info.Change == "" {
			if info.Type == FILE {
				antigo, err := db.GetString(fmt.Sprintf("select %s from %s where %s=$1", field, c.Name, c.Pk), tau.PStr(r, c.Pk))
				if err != nil {
					return tau.Error(w, "Erro ao tentar pegar o nome do arquivo antigo.", err)
				}

				file, err := tau.Upload(r, field, antigo)
				if err != nil {
					if err == http.ErrMissingFile {
						continue
					}
					return tau.Error(w, "Erro no upload do arquivo.", err)
				}

				if fields != "" {
					fields += ", "
				}
				fields += field + "=$" + strconv.Itoa(i)
				param = append(param, file.Filename)
				i++

				if info.FileSizeColumn != "" {
					fields += ", " + info.FileSizeColumn + "=$" + strconv.Itoa(i)
					param = append(param, file.Size)
					i++
				}

				if info.FileNameColumn != "" {
					fields += ", " + info.FileNameColumn + "=$" + strconv.Itoa(i)
					param = append(param, file.OriginalName)
					i++
				}
			} else {
				if fields != "" {
					fields += ", "
				}
				fields += field + "=$" + strconv.Itoa(i)

				v := tau.PStr(r, field)
				if (v == "") && info.Nullable {
					param = append(param, nil)
				} else {
					param = append(param, v)
				}

				i++
			}
		}
	}
	param = append(param, tau.PStr(r, c.Pk))

	sql := fmt.Sprintf("update %s set %s where %s=$%d", c.Name, fields, c.Pk, i)

	err = db.Execute(r, sql, param...)
	if err != nil {
		return tau.Error(w, "Registro atualizado.", err)
	}

	return tau.Success(w, "Registro atualizado.")
}

func (c Table) retrieve(w http.ResponseWriter, r *http.Request) error {
	id := tau.PStr(r, "id")

	res, err := c.data("R", id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do registro.", err)
	}

	return tau.Data(w, res)
}

func (c Table) list(w http.ResponseWriter, r *http.Request) error {
	filters := tau.PMapStr(r, "filters")
	cols := tau.PSliceStr(r, "cols")
	order := tau.PStr(r, "order")
	page := tau.PInt(r, "page")
	size := tau.PInt(r, "size")
	sort := tau.PStr(r, "sort")

	f := []string{}

	fields := ""
	for name := range c.Fields {
		if name == c.Pk || slices.Contains(cols, name) {
			if fields != "" {
				fields += ", "
			}
			fields += name
		}
		f = append(f, name)
	}

	where := ""
	for key, value := range filters {
		if slices.Contains(f, key) {
			if where != "" {
				where += " and "
			}
			switch c.Fields[key].Type {
			case STRING:
				where += key + " ilike '%" + value + "%'"
			default:
				where += key + "='" + value + "'"
			}
		}
	}

	if where == "" {
		where = "true"
	}

	var sql, sqlCount string

	if c.SQLList != "" {
		sqlTemp := strings.Replace(c.SQLList, "{fields}", fields, 1)
		sqlTemp = strings.Replace(sqlTemp, "{where}", where, 1)
		sql = fmt.Sprintf("%s order by %s %s limit %d offset %d", sqlTemp, sort, order, size, (page-1)*size)

		sqlTemp = strings.Replace(c.SQLList, "{fields}", "count(*) as qtd", 1)
		sqlCount = strings.Replace(sqlTemp, "{where}", where, 1)
	} else {
		sql = fmt.Sprintf("select %s from %s where %s order by %s %s limit %d offset %d", fields, c.Name, where, sort, order, size, (page-1)*size)
		sqlCount = fmt.Sprintf("select count(*) as qtd from %s where %s", c.Name, where)
	}

	rows, err := db.GetAll(sql)
	if err != nil {
		tau.Error(w, "Erro ao listar os registros.", err)
		return err
	}

	count, err := db.GetInt(sqlCount)
	if err != nil {
		tau.Error(w, "Erro ao contar os registros.", err)
		return err
	}

	tau.Data(w, map[string]any{
		"count": count,
		"rows":  rows,
		"size":  size,
		"page":  page,
	})

	return nil
}

func (c Table) deleteForm(w http.ResponseWriter, r *http.Request) error {
	id := tau.PStr(r, "id")

	res, err := c.data("D", id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do registro.", err)
	}

	return tau.Data(w, res)
}

func (c Table) delete(w http.ResponseWriter, r *http.Request) error {
	id := tau.PStr(r, "id")

	if c.OnBeforeDelete != nil {
		err := c.OnBeforeDelete(w, r)
		if err != nil {
			return err
		}
	}

	sql := `select conrelid::regclass AS table_name, attname as column_name
	from pg_constraint c 
	join pg_attribute a on a.attrelid=c.conrelid and a.attnum=any(c.conkey)
	where confrelid=$1::regclass and confdeltype='a'`
	rows, err := db.GetAll(sql, c.Name)
	if err != nil {
		return tau.Error(w, "Erro ao pegar as referências.", err)
	}
	for _, row := range rows {
		sql = fmt.Sprintf("select count(*) as qtd from %s where %s=$1", db.Str(row["table_name"]), db.Str(row["column_name"]))
		qtd, err := db.GetInt(sql, id)
		if err != nil {
			return tau.Error(w, "Erro ao calcular as referências", err)
		}
		if qtd > 0 {
			txt := fmt.Sprintf("Existe(m) %d registro(s) na tabela \"%s\" vinculado à ele.", qtd, db.Str(row["table_name"]))
			return tau.Error(w, "Não é possível remover o registro.", errors.New(txt))
		}
	}

	for field, info := range c.Fields {
		if info.Type == FILE {
			filename, err := db.GetString(fmt.Sprintf("select %s from %s where %s=$1", field, c.Name, c.Pk), id)
			if err != nil {
				return tau.Error(w, "Erro ao tentar pegar o nome do arquivo antigo.", err)
			}
			filename = configs.GetUploadPath() + "/" + filename
			if filename != "" {
				if _, err := os.Stat(filename); err == nil {
					os.Remove(filename)
				}
			}
		}
	}

	sql = fmt.Sprintf("delete from %s where %s=$1", c.Name, c.Pk)
	err = db.Execute(r, sql, id)

	if err != nil {
		return tau.Error(w, "Erro ao remover o registro.", err)
	}

	return tau.Success(w, "Registro removido.")
}

func (c Table) export(w http.ResponseWriter, r *http.Request) error {
	filters := tau.PMapStr(r, "filters")
	cols := tau.PSliceStr(r, "cols")
	order := tau.PStr(r, "order")
	sort := tau.PStr(r, "sort")

	f := []string{}

	fields := ""
	for name := range c.Fields {
		if name == c.Pk || slices.Contains(cols, name) {
			if fields != "" {
				fields += ", "
			}
			fields += name
		}
		f = append(f, name)
	}

	where := ""
	for key, value := range filters {
		if slices.Contains(f, key) {
			if where != "" {
				where += " and "
			}
			switch c.Fields[key].Type {
			case STRING:
				where += key + " ilike '%" + value + "%'"
			default:
				where += key + "='" + value + "'"
			}
		}
	}

	if where == "" {
		where = "true"
	}

	var sql string
	if c.SQLList != "" {
		if where == "" {
			where = "true"
		}

		sqlTemp := strings.Replace(c.SQLList, "{fields}", fields, 1)
		sqlTemp = strings.Replace(sqlTemp, "{where}", where, 1)

		sql = fmt.Sprintf("%s order by %s %s", sqlTemp, sort, order)
	} else {
		sql = fmt.Sprintf("select %s from %s%s order by %s %s", fields, c.Name, where, sort, order)
	}

	rows, err := db.GetAll(sql)
	if err == nil {
		tau.Data(w, rows)
	}

	return err
}

func (c Table) unifySearch(w http.ResponseWriter, r *http.Request) error {
	key := tau.PStr(r, "key")

	rows, err := db.GetAll(c.SQLUnify, "%"+key+"%")
	if err == nil {
		tau.Data(w, rows)
	}
	return err
}

func (c Table) unify(w http.ResponseWriter, r *http.Request) error {
	permanece := tau.PStr(r, "permanece")
	apaga := tau.PStr(r, "apaga")

	sql := `select conrelid::regclass AS table_name, attname as column_name
	from pg_constraint c 
	join pg_attribute a on a.attrelid=c.conrelid and a.attnum=any(c.conkey)
	where confrelid=$1::regclass and confupdtype='a'`

	rows, err := db.GetAll(sql, c.Name)
	if err != nil {
		return tau.Error(w, "Erro ao pegar as referências.", err)
	}

	for _, row := range rows {
		sql = fmt.Sprintf("update %s set %s=$1 where %s=$2", db.Str(row["table_name"]), db.Str(row["column_name"]), db.Str(row["column_name"]))
		err = db.Execute(r, sql, permanece, apaga)
		if err != nil {
			return tau.Error(w, "Erro ao unificar as referências", err)
		}
	}

	sql = fmt.Sprintf("delete from %s where %s=$1", c.Name, c.Pk)
	err = db.Execute(r, sql, apaga)
	if err != nil {
		return tau.Error(w, "Erro ao apagar o registro.", err)
	}

	return tau.Success(w, "Registro unificado.")
}

func (c Table) options(w http.ResponseWriter, r *http.Request) error {
	field := tau.PStr(r, "campo")
	filter := tau.PStr(r, "filtro")

	f, ok := c.Fields[field]
	if !ok {
		return tau.Error(w, "Campo não encontrado.", errors.New("CAMPO NAO ENCONTRADO"))
	}
	var res []map[string]any
	var err error

	sql := strings.ReplaceAll(f.Sql, "{filter}", "'"+filter+"'")

	switch f.Type {
	case FIND:
		chave := tau.PStr(r, "key")
		res, err = db.GetAll(sql, "%"+chave+"%")
	case OPTION:
		res, err = db.GetAll(sql)
		res = slices.Insert(res, 0, map[string]any{
			"text":  "---",
			"value": "",
		})
	default:
		return tau.Error(w, "O campo não tem opções para ser listado.", errors.New("CAMPO NAO LISTAVEL"))
	}

	if err != nil {
		return tau.Error(w, "Erro ao rodar a consulta.", err)
	}
	return tau.Data(w, res)
}

func (c Table) title(w http.ResponseWriter, r *http.Request) error {
	id := tau.PStr(r, "fkey")

	res, err := db.GetString(c.SQLTitle, id)
	if err != nil {
		return tau.Error(w, "Erro ao tentar pegar o titulo.", err)
	}

	return tau.Data(w, res)
}

func (c Table) Run(w http.ResponseWriter, r *http.Request) error {
	p := strings.Split(r.URL.Path, ".")

	var result error

	switch p[1] {
	case "listar":
		result = c.list(w, r)
	case "cadastrarForm":
		result = c.createForm(w, r)
	case "cadastrar":
		result = c.create(w, r)
	case "dados":
		result = c.retrieve(w, r)
	case "atualizarForm":
		result = c.updateForm(w, r)
	case "atualizar":
		result = c.update(w, r)
	case "apagarForm":
		result = c.deleteForm(w, r)
	case "apagar":
		result = c.delete(w, r)
	case "exportar":
		result = c.export(w, r)
	case "unificarBuscar":
		result = c.unifySearch(w, r)
	case "unificar":
		result = c.unify(w, r)
	case "opcoes":
		result = c.options(w, r)
	case "titulo":
		result = c.title(w, r)
	case "principal":
		result = c.main(w, r)
	}

	return result
}

func Handle(crud string, path string, handlerCrud func(http.ResponseWriter, *http.Request) error) {
	tau.Handle(path+".principal", handlerCrud)
	tau.Handle(path+".titulo", handlerCrud)
	tau.Handle(path+".listar", handlerCrud)
	tau.Handle(path+".valores", handlerCrud)
	tau.Handle(path+".opcoes", handlerCrud)

	for _, c := range crud {
		switch string(c) {
		case "C":
			tau.Handle(path+".cadastrarForm", handlerCrud)
			tau.Handle(path+".cadastrar", handlerCrud)
		case "R":
			tau.Handle(path+".dados", handlerCrud)
		case "U":
			tau.Handle(path+".atualizarForm", handlerCrud)
			tau.Handle(path+".atualizar", handlerCrud)
		case "D":
			tau.Handle(path+".apagarForm", handlerCrud)
			tau.Handle(path+".apagar", handlerCrud)
		case "E":
			tau.Handle(path+".exportar", handlerCrud)
		case "J":
			tau.Handle(path+".unificar", handlerCrud)
			tau.Handle(path+".unificarBuscar", handlerCrud)
		}
	}
}
